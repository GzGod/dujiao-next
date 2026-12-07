package herosms

import (
	"fmt"
	"time"

	"github.com/dujiao-next/internal/constants"
	fulfillment "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderapp "github.com/dujiao-next/internal/modules/order/application"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// recordReceipt commits the activation and its corresponding merchandise delivery together.
func recordReceipt(db *gorm.DB, a *Activation, code string, now time.Time) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var parent orderdomain.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("paid_at is not null AND deleted_at is null").First(&parent, a.OrderID).Error; err != nil {
			return err
		}
		switch parent.Status {
		case constants.OrderStatusPaid, constants.OrderStatusFulfilling, constants.OrderStatusPartiallyDelivered, constants.OrderStatusDelivered, constants.OrderStatusCompleted:
		default:
			return fmt.Errorf("order no longer eligible for delivery")
		}
		var itemIDs []uint
		if err := tx.Table("order_items i").Joins("join products p on p.id=i.product_id").Joins("join orders o on o.id=i.order_id").Where("(o.id=? OR o.parent_id=?) AND o.deleted_at is null AND i.deleted_at is null AND p.slug=?", parent.ID, parent.ID, heroSMSProductSlug).Pluck("i.order_id", &itemIDs).Error; err != nil {
			return err
		}
		if len(itemIDs) != 1 {
			return fmt.Errorf("ambiguous SMS order item")
		}
		target := itemIDs[0]
		var items int64
		if err := tx.Table("order_items").Where("order_id=? AND deleted_at is null", target).Count(&items).Error; err != nil {
			return err
		}
		if items != 1 {
			return fmt.Errorf("SMS delivery requires a separate order item")
		}
		result := tx.Model(&Activation{}).Where("id=? AND status=?", a.ID, "waiting").Updates(map[string]any{"sms_code": code, "status": "received", "updated_at": now})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return tx.First(a, a.ID).Error
		}
		data := jsonmap.JSON{"note": "自动发卡 · 短信接码", "entries": []map[string]string{
			{"key": "取号次数", "value": fmt.Sprint(a.Attempt)}, {"key": "取号时间 (UTC)", "value": a.CreatedAt.UTC().Format(time.DateTime)}, {"key": "收码时间 (UTC)", "value": now.UTC().Format(time.DateTime)}, {"key": "耗时", "value": fmt.Sprintf("%.0f 秒", now.Sub(a.CreatedAt).Seconds())}}}
		f := fulfillment.Fulfillment{OrderID: target, Type: constants.FulfillmentTypeAuto, Status: constants.FulfillmentStatusDelivered, DeliveredAt: &now, LogisticsJSON: data}
		if err := tx.Create(&f).Error; err != nil {
			return err
		}
		result = tx.Model(&orderdomain.Order{}).Where("id=? AND status IN ?", target, []string{"paid", "fulfilling", "partially_delivered", "delivered"}).Update("status", constants.OrderStatusDelivered)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("item no longer deliverable")
		}
		if target != parent.ID {
			var children []orderdomain.Order
			if err := tx.Where("parent_id=? AND deleted_at is null", parent.ID).Find(&children).Error; err != nil {
				return err
			}
			if err := tx.Model(&parent).Update("status", orderapp.CalcParentStatus(children, parent.Status)).Error; err != nil {
				return err
			}
		}
		a.SMSCode = code
		a.Status = "received"
		a.UpdatedAt = now
		return nil
	})
}
