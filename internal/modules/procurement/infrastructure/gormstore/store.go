package gormstore

import (
	"errors"
	"strings"
	"time"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	orderriskdomain "github.com/dujiao-next/internal/modules/orderrisk/domain"

	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/modules/procurement/infrastructure/orderreader"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Store struct {
	db *gorm.DB
}

var _ procurementcontract.Repository = (*Store)(nil)

func New(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) GetByID(id uint) (*procurementdomain.Order, error) {
	var order procurementdomain.Order
	if err := preloadProcurement(s.active()).First(&order, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := s.attachLocalOrder(&order); err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *Store) GetByLocalOrderID(localOrderID uint) (*procurementdomain.Order, error) {
	return s.first("local_order_id = ?", localOrderID)
}

func (s *Store) GetByLocalOrderNo(localOrderNo string) (*procurementdomain.Order, error) {
	return s.first("local_order_no = ?", localOrderNo)
}

func (s *Store) first(query string, argument any) (*procurementdomain.Order, error) {
	var order procurementdomain.Order
	if err := preloadProcurement(s.active().Where(query, argument)).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := s.attachLocalOrder(&order); err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *Store) Create(order *procurementdomain.Order) error {
	return s.db.Omit(clause.Associations).Create(order).Error
}

func (s *Store) UpdateStatus(id uint, fromStatus, toStatus string, updates map[string]interface{}) (bool, error) {
	if updates == nil {
		updates = map[string]interface{}{}
	}
	if toStatus == "canceled" || toStatus == "refunded" {
		updates["bill_cleared_at"] = gorm.Expr("COALESCE(bill_cleared_at, ?)", time.Now())
	}
	updates["status"] = toStatus
	result := s.db.Model(&procurementdomain.Order{}).
		Where("id = ? AND deleted_at IS NULL AND status = ?", id, fromStatus).
		Updates(updates)
	return result.RowsAffected == 1, result.Error
}

func (s *Store) List(filter procurementcontract.ListFilter) ([]procurementdomain.Order, int64, error) {
	query := applyFilter(s.active().Model(&procurementdomain.Order{}), filter)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = preloadProcurement(query.Order("created_at DESC"))
	if filter.Page > 0 && filter.PageSize > 0 {
		query = query.Offset((filter.Page - 1) * filter.PageSize).Limit(filter.PageSize)
	}
	var orders []procurementdomain.Order
	if err := query.Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	if err := s.attachLocalOrders(orders); err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (s *Store) StatsByStatus(filter procurementcontract.ListFilter) (map[string]int64, error) {
	filter.Status = ""
	type row struct {
		Status string
		Count  int64
	}
	var rows []row
	query := applyFilter(s.active().Model(&procurementdomain.Order{}), filter)
	if err := query.Select("status, COUNT(*) as count").Group("status").Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := make(map[string]int64, len(rows))
	for _, item := range rows {
		result[item.Status] = item.Count
	}
	return result, nil
}

func (s *Store) ListByConnectionAndTimeRange(connectionID uint, start, end time.Time) ([]procurementdomain.Order, error) {
	var orders []procurementdomain.Order
	query := preloadProcurement(s.active().Where(
		"connection_id = ? AND created_at >= ? AND created_at <= ?",
		connectionID, start, end,
	))
	if err := query.Find(&orders).Error; err != nil {
		return nil, err
	}
	if err := s.attachLocalOrders(orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *Store) active() *gorm.DB {
	return s.db.Where("procurement_orders.deleted_at IS NULL")
}

func preloadProcurement(query *gorm.DB) *gorm.DB {
	return query.Preload("Connection", "deleted_at IS NULL")
}

func applyFilter(query *gorm.DB, filter procurementcontract.ListFilter) *gorm.DB {
	if filter.AfterSaleState != "" {
		query = query.Where("after_sale_state = ?", filter.AfterSaleState)
	}
	if filter.ConnectionID > 0 {
		query = query.Where("connection_id = ?", filter.ConnectionID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.LocalOrderNo != "" {
		query = query.Where("local_order_no = ?", filter.LocalOrderNo)
	}
	if filter.UpstreamOrderNo != "" {
		query = query.Where("upstream_order_no = ?", filter.UpstreamOrderNo)
	}
	if filter.CreatedFrom != nil {
		query = query.Where("created_at >= ?", *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		query = query.Where("created_at <= ?", *filter.CreatedTo)
	}
	return query
}

func (s *Store) attachLocalOrder(order *procurementdomain.Order) error {
	if order == nil || order.LocalOrderID == 0 {
		return nil
	}
	var local orderdomain.Order
	if err := s.db.
		Where("orders.deleted_at IS NULL").
		Preload("Items", "deleted_at IS NULL").
		First(&local, order.LocalOrderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	snapshot := orderreader.MapOrder(local)
	order.LocalOrder = &snapshot
	return nil
}

func (s *Store) attachLocalOrders(orders []procurementdomain.Order) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(orders))
	for i := range orders {
		if orders[i].LocalOrderID > 0 {
			ids = append(ids, orders[i].LocalOrderID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var locals []orderdomain.Order
	if err := s.db.
		Where("orders.deleted_at IS NULL AND id IN ?", ids).
		Preload("Items", "deleted_at IS NULL").
		Find(&locals).Error; err != nil {
		return err
	}
	byID := make(map[uint]procurementdomain.LocalOrder, len(locals))
	for i := range locals {
		byID[locals[i].ID] = orderreader.MapOrder(locals[i])
	}
	for i := range orders {
		if snapshot, ok := byID[orders[i].LocalOrderID]; ok {
			snapshot := snapshot
			orders[i].LocalOrder = &snapshot
		}
	}
	return nil
}

// BeginAfterSale uses a database compare-and-set so multiple workers cannot
// start different remote operations for the same delivery concurrently.
func (s *Store) BeginAfterSale(id uint, kind, requestID, reason string, revision int) (bool, error) {
	state := "processing"
	if kind == "refund" {
		state = "pending_review"
	}
	result := s.active().Model(&procurementdomain.Order{}).Where("id = ? AND status IN ? AND after_sale_state IN ?", id, []string{"fulfilled", "completed"}, []string{"", "completed", "rejected"}).Where("code_revision = 0 OR code_revision = ?", revision).Updates(map[string]interface{}{"after_sale_kind": kind, "after_sale_request_id": requestID, "after_sale_state": state, "after_sale_reason": reason, "after_sale_expected_revision": revision, "updated_at": time.Now()})
	return result.RowsAffected == 1, result.Error
}
func (s *Store) CompleteReplacement(id uint, requestID, code string, revision int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var order procurementdomain.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, id).Error; err != nil {
			return err
		}
		if order.AfterSaleKind != "replace" || order.AfterSaleRequestID != requestID {
			return errors.New("replacement operation conflict")
		}
		if order.AfterSaleState == "completed" {
			return nil
		}
		if order.AfterSaleState != "processing" {
			return errors.New("replacement state conflict")
		}
		result := updateArchivedDelivery(tx, order.LocalOrderID, map[string]interface{}{"payload": code, "redemption_progress": "unused", "updated_at": time.Now()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("delivery missing")
		}
		return tx.Model(&order).Updates(map[string]interface{}{"after_sale_state": "completed", "upstream_payload": code, "code_revision": revision, "observed_progress": "unused", "updated_at": time.Now()}).Error
	})
}

func (s *Store) ReviewAfterSale(id uint, from, to string, adminID uint, remark string) (bool, error) {
	changed := false
	err := s.db.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{"after_sale_state": to, "after_sale_admin_id": adminID, "after_sale_review_remark": remark, "updated_at": time.Now()}
		if to == "refunded" {
			updates["bill_cleared_at"] = gorm.Expr("COALESCE(bill_cleared_at, ?)", time.Now())
			updates["status"] = "refunded"
			updates["upstream_payload"] = ""
			updates["observed_progress"] = "destroyed"
		}
		result := tx.Model(&procurementdomain.Order{}).Where("id = ? AND deleted_at IS NULL AND after_sale_kind = ? AND after_sale_state = ?", id, "refund", from).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return nil
		}
		changed = true
		if to == "refunded" {
			var order procurementdomain.Order
			if err := tx.First(&order, id).Error; err != nil {
				return err
			}
			return updateArchivedDelivery(tx, order.LocalOrderID, map[string]interface{}{"status": "refunded", "payload": "", "redemption_progress": "no_longer_unused", "updated_at": time.Now()}).Error
		}
		return nil
	})
	return changed, err
}

func updateArchivedDelivery(tx *gorm.DB, orderID uint, updates map[string]interface{}) *gorm.DB {
	query := tx.Where("order_id = ?", orderID)
	var delivery lifecycleFulfillmentRecord
	read := query.Select("id", "payload", "redemption_previous_hashes").Clauses(clause.Locking{Strength: "UPDATE"}).Find(&delivery)
	if read.Error != nil || read.RowsAffected == 0 {
		return read
	}
	hashes := orderriskdomain.RedemptionPayloadHashes(delivery.Payload)
	if len(hashes) > 0 {
		previous := strings.Fields(delivery.RedemptionPreviousHashes)
		updates["redemption_previous_hashes"] = strings.Join(append(previous, hashes...), " ")
	}
	return tx.Model(&delivery).Updates(updates)
}

func (s *Store) RecordReleaseBatch(order *procurementdomain.Order, state *procurementcontract.RedemptionState) error {
	if state == nil || !state.CodeValid || state.ReleaseStatus != "released" || state.ReleaseMode == "refund_only" || state.ReleaseGeneration < 1 || state.RedemptionVersion < 1 || state.Financial != "paid" {
		return nil
	}
	var upstreamSKUID uint
	var existingAlias procurementdomain.RedemptionAlias
	if err := s.db.Select("upstream_sku_id").Where("connection_id = ? AND upstream_order_no = ?", order.ConnectionID, order.UpstreamOrderNo).Order("id ASC").First(&existingAlias).Error; err == nil {
		upstreamSKUID = existingAlias.UpstreamSKUID
	}
	batch := procurementdomain.ReleaseBatch{
		ConnectionID:      order.ConnectionID,
		UpstreamOrderNo:   order.UpstreamOrderNo,
		Generation:        state.ReleaseGeneration,
		ProcurementID:     order.ID,
		UpstreamSKUID:     upstreamSKUID,
		ReleaseReason:     state.ReleaseReason,
		RedemptionVersion: state.RedemptionVersion,
		Status:            "available",
	}
	return s.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "connection_id"}, {Name: "upstream_order_no"}, {Name: "generation"}}, DoNothing: true}).Create(&batch).Error
}
