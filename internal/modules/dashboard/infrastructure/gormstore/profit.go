package gormstore

import (
	"fmt"
	"sort"
	"strings"
	"time"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	"github.com/dujiao-next/internal/constants"
	dashboard "github.com/dujiao-next/internal/modules/dashboard/contract"
)

// Matched once per local order. Catalog cost remains the fallback until a bill exists.
const creditBills = `SELECT p.* FROM procurement_orders p
 JOIN site_connections c ON c.id = p.connection_id
 WHERE c.protocol = 'gptget' AND p.deleted_at IS NULL AND p.upstream_amount > 0
 AND (p.upstream_order_no <> '' OR p.upstream_order_id > 0)
 AND p.status IN ('accepted','fulfilled','completed','canceled','refunded')`

// Upgrade orders have no catalog line. Prefer real lines when either the
// order or its children already carry the sale, so reports count it once.
const profitLines = `SELECT order_id,total_price-coupon_discount AS revenue,cost_price*quantity AS cost
 FROM order_items WHERE deleted_at IS NULL
 UNION ALL
 SELECT o.id,o.total_amount-o.invoice_fee_amount,CAST(u.supply_price AS numeric)
 FROM gpt_upgrade_orders u JOIN orders o ON o.id=u.local_order_id AND o.order_no=u.local_order_no
 WHERE o.currency=u.currency AND NOT EXISTS (SELECT 1 FROM order_items i JOIN orders child ON child.id=i.order_id
 WHERE i.deleted_at IS NULL AND child.deleted_at IS NULL AND (child.id=o.id OR child.parent_id=o.id))`

func profitOrderStatuses() []string {
	statuses := append([]string{}, paidOrderStatuses()...)
	return append(statuses, constants.OrderStatusRefunded)
}

type refundAdjustmentRow struct {
	Day                string
	RefundAmount       float64
	RefundedCost       float64
	PaymentFeeRefunded float64
}

// A bill already cleared before a customer refund has no remaining cost on that
// portion. Ties are assigned to the refund first, then the remaining clearance.
const billClearTime = "COALESCE(bill.bill_cleared_at, bill.updated_at)"

func (r *Store) getRefundAdjustments(startAt, endAt time.Time) ([]refundAdjustmentRow, error) {
	day := dateGroupExpr(r.db, "refund.created_at", startAt.Location(), startAt)
	where, args := timeRangeQuery(r.db, "refund.created_at", startAt, endAt)
	// Group item snapshots per leaf before considering bills or reseller margin.
	leafCosts := `SELECT o.id,o.parent_id,o.currency,o.reseller_profit_amount,
 SUM(i.cost) AS snapshot_cost
 FROM orders o JOIN (` + profitLines + `) i ON i.order_id=o.id
 WHERE o.deleted_at IS NULL GROUP BY o.id,o.parent_id,o.currency,o.reseller_profit_amount`
	remaining := `COALESCE((SELECT SUM(CASE WHEN bill.status IN ('canceled','refunded') AND ` + billClearTime + ` < refund.created_at
 THEN 0 ELSE bill.upstream_amount END) FROM (` + creditBills + `) bill
 WHERE bill.local_order_id=leaf.id AND bill.upstream_currency=leaf.currency),leaf.snapshot_cost) + leaf.reseller_profit_amount`
	var rows []refundAdjustmentRow
	err := r.db.Table("order_refund_records refund").Joins("JOIN orders original ON original.id=refund.order_id").
		Select(day+` AS day, refund.amount * (1.0 - COALESCE(1.0 * original.invoice_fee_amount / NULLIF(original.total_amount,0),0)) AS refund_amount,
 refund.payment_fee_refunded_amount AS payment_fee_refunded,
 COALESCE(1.0 * refund.amount / NULLIF(original.total_amount,0) *
 (SELECT SUM(`+remaining+`) FROM (`+leafCosts+`) leaf WHERE leaf.id=original.id OR leaf.parent_id=original.id),0) AS refunded_cost`).
		Where("refund.deleted_at IS NULL AND "+where, args...).Scan(&rows).Error
	return rows, err
}

// GetProfitOverview 获取利润总览统计
func (r *Store) GetProfitOverview(startAt, endAt time.Time) (dashboard.ProfitOverviewRow, error) {
	result := dashboard.ProfitOverviewRow{}
	rows, err := r.GetProfitTrends(startAt, endAt)
	if err != nil {
		return result, err
	}
	for _, row := range rows {
		result.TotalRevenue += row.Revenue
		result.TotalCost += row.Cost
		result.RefundedCost += row.RefundedCost
		result.PaymentFee += row.PaymentFee
	}
	return result, nil
}

// GetProfitTrends 获取利润趋势
func (r *Store) GetProfitTrends(startAt, endAt time.Time) ([]dashboard.ProfitTrendRow, error) {
	orderDayExpr := dateGroupExpr(r.db, "orders.created_at", startAt.Location(), startAt)

	rows := make([]dashboard.ProfitTrendRow, 0)
	timeWhere, timeArgs := timeRangeQuery(r.db, "orders.created_at", startAt, endAt)
	args := append(timeArgs, profitOrderStatuses())
	sales := r.db.Table("("+profitLines+") line").Select(fmt.Sprintf(`
 %s AS day, orders.id, orders.currency, orders.reseller_profit_amount,
 SUM(line.revenue) AS revenue,
 SUM(line.cost) AS snapshot_cost`, orderDayExpr)).
		Joins("JOIN orders ON orders.id = line.order_id").
		Where("orders.deleted_at IS NULL AND "+timeWhere+" AND orders.status IN ?", args...).
		Group("orders.id, orders.currency, orders.reseller_profit_amount, " + orderDayExpr)
	if err := r.db.Table("(?) sales", sales).
		Select(`sales.day, SUM(sales.revenue) AS revenue,
 SUM(COALESCE((SELECT SUM(bill.upstream_amount) FROM (` + creditBills + `) bill
 WHERE bill.local_order_id = sales.id AND bill.upstream_currency = sales.currency),sales.snapshot_cost)
 + sales.reseller_profit_amount) AS cost`).
		Group("sales.day").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	refundRows, err := r.getRefundAdjustments(startAt, endAt)
	if err != nil {
		return nil, err
	}

	type paymentFeeTrendRow struct {
		Day        string
		PaymentFee float64 `gorm:"column:payment_fee"`
	}
	paymentFeeRows := make([]paymentFeeTrendRow, 0)
	paymentFeeDayExpr := dateGroupExpr(r.db, "payments.created_at", startAt.Location(), startAt)
	paymentTimeWhere, paymentTimeArgs := timeRangeQuery(r.db, "created_at", startAt, endAt)
	paymentArgs := append(paymentTimeArgs, constants.PaymentStatusSuccess, constants.PaymentProviderWallet, constants.PaymentFeePolicyMerchantAbsorbed)
	if err := r.db.Model(&paymentdomain.Payment{}).
		Select(fmt.Sprintf(`
			%s as day,
			COALESCE(SUM(fee_amount), 0) as payment_fee
		`, paymentFeeDayExpr)).
		Where("deleted_at IS NULL AND "+paymentTimeWhere+" AND status = ? AND provider_type <> ? AND fee_policy = ?", paymentArgs...).
		Group(paymentFeeDayExpr).
		Scan(&paymentFeeRows).Error; err != nil {
		return nil, err
	}

	byDay := make(map[string]dashboard.ProfitTrendRow, len(rows)+len(refundRows))
	for _, row := range rows {
		byDay[row.Day] = row
	}
	// A supplier clearance only reverses the share not already reversed by customer refunds.
	clearedAt := billClearTime
	clearedDay := dateGroupExpr(r.db, clearedAt, startAt.Location(), startAt)
	clearedWhere, clearedArgs := timeRangeQuery(r.db, clearedAt, startAt, endAt)
	var cleared []dashboard.ProfitTrendRow
	refundedShare := `COALESCE((SELECT SUM(1.0 * refund.amount / NULLIF(original.total_amount,0))
 FROM order_refund_records refund JOIN orders original ON original.id=refund.order_id
 WHERE refund.deleted_at IS NULL AND (original.id=orders.id OR original.id=orders.parent_id)
 AND refund.created_at <= ` + billClearTime + `),0)`
	if err := r.db.Table("("+creditBills+") bill").
		Select(clearedDay+" AS day, SUM(bill.upstream_amount * (1 - CASE WHEN "+refundedShare+" > 1 THEN 1 ELSE "+refundedShare+" END)) AS cost").
		Joins("JOIN orders ON orders.id = bill.local_order_id AND orders.currency = bill.upstream_currency").
		Where("orders.deleted_at IS NULL AND orders.status IN ?", profitOrderStatuses()).
		Where("EXISTS (SELECT 1 FROM order_items i WHERE i.order_id = orders.id AND i.deleted_at IS NULL)").
		Where("bill.status IN ('canceled','refunded') AND "+clearedWhere, clearedArgs...).
		Group(clearedDay).Scan(&cleared).Error; err != nil {
		return nil, err
	}
	for _, reversal := range cleared {
		row := byDay[reversal.Day]
		row.Day = reversal.Day
		row.Cost -= reversal.Cost
		byDay[row.Day] = row
	}
	for _, refundRow := range refundRows {
		day := refundRow.Day
		if day == "" {
			continue
		}
		row := byDay[day]
		row.Day = day
		row.Revenue -= refundRow.RefundAmount
		row.RefundedCost += refundRow.RefundedCost
		row.PaymentFee -= refundRow.PaymentFeeRefunded
		byDay[day] = row
	}
	for _, paymentFeeRow := range paymentFeeRows {
		day := strings.TrimSpace(paymentFeeRow.Day)
		if day == "" {
			continue
		}
		row := byDay[day]
		row.Day = day
		row.PaymentFee += paymentFeeRow.PaymentFee
		byDay[day] = row
	}

	merged := make([]dashboard.ProfitTrendRow, 0, len(byDay))
	for _, row := range byDay {
		merged = append(merged, row)
	}
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Day < merged[j].Day
	})
	return merged, nil
}
