package gormstore

import (
	"context"
	"errors"
	"gorm.io/gorm/logger"
	"strings"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/queue"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/telegramidentity"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Lifecycle owns the procurement-side persistence operations that span
// fulfillments and parent/child order status. It deliberately uses private
// records through the procurement-owned store.
type Lifecycle struct {
	db                 *gorm.DB
	queue              StatusEmailQueue
	settings           *settingsapp.Service
	defaultEmailConfig config.EmailConfig
}

var _ procurementcontract.OrderLifecycle = (*Lifecycle)(nil)

type StatusEmailQueue interface {
	EnqueueOrderStatusEmail(payload queue.OrderStatusEmailPayload, opts ...asynq.Option) error
}

type lifecycleOrderRecord struct {
	RiskHoldStatus string
	ID             uint                   `gorm:"primarykey"`
	ParentID       *uint                  `gorm:"index"`
	UserID         uint                   `gorm:"index;not null"`
	GuestEmail     string                 `gorm:"index"`
	Status         string                 `gorm:"index;not null"`
	DeletedAt      gorm.DeletedAt         `gorm:"index"`
	Children       []lifecycleOrderRecord `gorm:"foreignKey:ParentID"`
}

func (lifecycleOrderRecord) TableName() string { return "orders" }

type lifecycleUserRecord struct {
	ID        uint `gorm:"primarykey"`
	Email     string
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (lifecycleUserRecord) TableName() string { return "users" }

type lifecycleFulfillmentRecord struct {
	RedemptionPreviousHashes string         `gorm:"type:text"`
	RedemptionProgress       string         `gorm:"type:varchar(24)"`
	ID                       uint           `gorm:"primarykey"`
	OrderID                  uint           `gorm:"uniqueIndex;not null"`
	Type                     string         `gorm:"not null"`
	Status                   string         `gorm:"not null"`
	Payload                  string         `gorm:"type:text"`
	LogisticsJSON            jsonmap.JSON   `gorm:"type:json"`
	DeliveredAt              *time.Time     `gorm:"index"`
	CreatedAt                time.Time      `gorm:"index"`
	UpdatedAt                time.Time      `gorm:"index"`
	DeletedAt                gorm.DeletedAt `gorm:"index"`
}

func (lifecycleFulfillmentRecord) TableName() string { return "fulfillments" }

func NewLifecycle(
	db *gorm.DB,
	queueClient StatusEmailQueue,
	settings *settingsapp.Service,
	defaultEmailConfig config.EmailConfig,
) *Lifecycle {
	return &Lifecycle{
		db: db, queue: queueClient, settings: settings, defaultEmailConfig: defaultEmailConfig,
	}
}

func (s *Store) NewLifecycle(
	queueClient StatusEmailQueue,
	settings *settingsapp.Service,
	defaultEmailConfig config.EmailConfig,
) *Lifecycle {
	return NewLifecycle(s.db, queueClient, settings, defaultEmailConfig)
}

func (l *Lifecycle) CreateUpstreamFulfillment(orderID uint, fulfillment *procurementcontract.Fulfillment, now time.Time) error {
	deliveredAt := fulfillment.DeliveredAt
	if deliveredAt == nil {
		deliveredAt = &now
	}
	return l.db.Transaction(func(tx *gorm.DB) error {
		var initial lifecycleOrderRecord
		if err := tx.First(&initial, orderID).Error; err != nil {
			return err
		}
		rootID := orderID
		if initial.ParentID != nil {
			rootID = *initial.ParentID
		}
		var root lifecycleOrderRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&root, rootID).Error; err != nil {
			return err
		}
		locked := root
		if rootID != orderID {
			// A populated primary key would constrain the child query to the parent ID.
			locked = lifecycleOrderRecord{}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&locked, orderID).Error; err != nil {
				return err
			}
		}
		if (root.RiskHoldStatus != "" && root.RiskHoldStatus != "released") ||
			(locked.RiskHoldStatus != "" && locked.RiskHoldStatus != "released") {
			return procurementcontract.ErrOrderRiskHeld
		}
		var existing lifecycleFulfillmentRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_id = ?", orderID).
			First(&existing).Error
		if err == nil {
			receipt := procurementcontract.Fulfillment{Type: existing.Type, Payload: existing.Payload, DeliveryData: existing.LogisticsJSON}
			if existing.Status != constants.FulfillmentStatusDelivered || !receipt.HasContent() {
				return errors.New("existing fulfillment is incomplete")
			}
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		progress := ""
		if fulfillment.Status == "unused" {
			progress = fulfillment.Status
		}
		return tx.Create(&lifecycleFulfillmentRecord{
			RedemptionProgress: progress,
			OrderID:            orderID, Type: constants.FulfillmentTypeUpstream,
			Status: constants.FulfillmentStatusDelivered, Payload: fulfillment.Payload,
			LogisticsJSON: fulfillment.DeliveryData, DeliveredAt: deliveredAt,
			CreatedAt: now, UpdatedAt: now,
		}).Error
	})
}

// CompleteDelivery commits the receipt, local delivery and parent rollup together with
// the procurement transition. On any error the original procurement remains retryable.
func (l *Lifecycle) CompleteDelivery(order *procurementdomain.Order, f *procurementcontract.Fulfillment, updates map[string]interface{}, now time.Time) (bool, string, error) {
	if !f.HasContent() {
		return false, "", errors.New("upstream delivery content missing")
	}
	var applied bool
	var parentStatus string
	err := l.db.Transaction(func(tx *gorm.DB) error {
		var err error
		applied, err = New(tx).UpdateStatus(order.ID, order.Status, constants.ProcurementStatusFulfilled, updates)
		if err != nil || !applied {
			return err
		}
		scoped := *l
		scoped.db = tx
		if err := scoped.CreateUpstreamFulfillment(order.LocalOrderID, f, now); err != nil {
			return err
		}
		var local lifecycleOrderRecord
		if err := tx.First(&local, order.LocalOrderID).Error; err != nil {
			return err
		}
		allowed := []string{constants.OrderStatusPaid, constants.OrderStatusFulfilling}
		if local.ParentID != nil {
			var parent lifecycleOrderRecord
			if err := tx.Where("status IN ?", append(allowed, constants.OrderStatusPartiallyDelivered)).First(&parent, *local.ParentID).Error; err != nil {
				return err
			}
		}
		change := tx.Model(&local).Where("status IN ?", allowed).Updates(map[string]interface{}{"status": constants.OrderStatusDelivered, "updated_at": now})
		if change.Error != nil {
			return change.Error
		}
		if change.RowsAffected != 1 {
			return errors.New("local order is no longer awaiting delivery")
		}
		if local.ParentID != nil {
			parentStatus, err = scoped.SyncParentStatus(*local.ParentID, now)
		}
		return err
	})
	return applied && err == nil, parentStatus, err
}

func (l *Lifecycle) SyncParentStatus(parentID uint, now time.Time) (string, error) {
	if parentID == 0 {
		return "", nil
	}
	var parent lifecycleOrderRecord
	if err := l.db.Preload("Children").First(&parent, parentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	if parent.ParentID != nil {
		return "", nil
	}
	if parent.Status == constants.OrderStatusCanceled {
		return parent.Status, nil
	}
	newStatus := calculateParentStatus(parent.Children, parent.Status)
	if newStatus == "" || newStatus == parent.Status {
		return parent.Status, nil
	}
	if err := l.db.Table(parent.TableName()).Where("id = ? AND deleted_at IS NULL", parent.ID).Updates(map[string]interface{}{
		"status": newStatus, "updated_at": now,
	}).Error; err != nil {
		return "", err
	}
	return newStatus, nil
}

func (l *Lifecycle) EnqueueStatusEmail(orderID uint, status string) (bool, error) {
	if l.queue == nil || orderID == 0 {
		return true, nil
	}
	if l.settings != nil {
		smtpSetting, err := l.settings.GetSMTPSetting(l.defaultEmailConfig)
		if err != nil {
			return false, err
		}
		if !smtpSetting.Enabled || !smtpSetting.OrderNotificationEnabled {
			return true, nil
		}
	}
	receiverEmail, err := l.resolveReceiverEmail(orderID)
	if err == nil {
		receiverEmail = strings.TrimSpace(receiverEmail)
		if receiverEmail == "" || telegramidentity.IsPlaceholderEmail(receiverEmail) {
			return true, nil
		}
	}
	if err := l.queue.EnqueueOrderStatusEmail(queue.OrderStatusEmailPayload{
		OrderID: orderID, Status: strings.TrimSpace(status),
	}); err != nil {
		return false, err
	}
	return false, nil
}

func (l *Lifecycle) resolveReceiverEmail(orderID uint) (string, error) {
	var order lifecycleOrderRecord
	if err := l.db.Select("user_id", "guest_email").First(&order, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	if order.UserID == 0 {
		return strings.TrimSpace(order.GuestEmail), nil
	}
	var user lifecycleUserRecord
	if err := l.db.Select("email").First(&user, order.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(user.Email), nil
}

func calculateParentStatus(children []lifecycleOrderRecord, currentStatus string) string {
	if len(children) == 0 {
		return currentStatus
	}
	counts := make(map[string]int, 8)
	for _, child := range children {
		counts[strings.ToLower(strings.TrimSpace(child.Status))]++
	}
	size := len(children)
	if counts[constants.OrderStatusCanceled] == size {
		return constants.OrderStatusCanceled
	}
	if counts[constants.OrderStatusRefunded] == size {
		return constants.OrderStatusRefunded
	}
	if counts[constants.OrderStatusRefunded] > 0 || counts[constants.OrderStatusPartiallyRefunded] > 0 {
		return constants.OrderStatusPartiallyRefunded
	}
	if counts[constants.OrderStatusCompleted] == size {
		return constants.OrderStatusCompleted
	}
	delivered := counts[constants.OrderStatusDelivered] + counts[constants.OrderStatusCompleted]
	if delivered == size {
		return constants.OrderStatusDelivered
	}
	if delivered > 0 {
		return constants.OrderStatusPartiallyDelivered
	}
	if counts[constants.OrderStatusFulfilling] > 0 {
		return constants.OrderStatusFulfilling
	}
	if counts[constants.OrderStatusPaid] > 0 {
		return constants.OrderStatusPaid
	}
	if counts[constants.OrderStatusPendingPayment] > 0 {
		return constants.OrderStatusPendingPayment
	}
	return currentStatus
}

// CheckRedemptionAccess gates operations that can expose a current code.
func (s *Store) CheckRedemptionAccess(ctx context.Context, orderID uint) error {
	var order lifecycleOrderRecord
	db := s.db.WithContext(ctx)
	if err := db.Select("id", "parent_id", "risk_hold_status").First(&order, orderID).Error; err != nil {
		return err
	}
	if heldForRedemption(order.RiskHoldStatus) {
		return procurementcontract.ErrOrderRiskHeld
	}
	if order.ParentID == nil {
		return nil
	}
	var parent lifecycleOrderRecord
	if err := db.Select("id", "risk_hold_status").First(&parent, *order.ParentID).Error; err != nil {
		return err
	}
	if heldForRedemption(parent.RiskHoldStatus) {
		return procurementcontract.ErrOrderRiskHeld
	}
	return nil
}

func heldForRedemption(status string) bool {
	return status != "" && status != "released"
}

// ObserveRedemptionProgress retires an unused observation only for the same
// code, so a delayed check cannot change the status of a replacement code.
func (s *Store) ObserveRedemptionProgress(ctx context.Context, order *procurementdomain.Order, code, progress string) error {
	if progress != "" && len(progress) <= 64 {
		observation := s.db.WithContext(ctx).Model(&procurementdomain.Order{}).
			Where("id = ? AND code_revision = ? AND upstream_order_no = ? AND deleted_at IS NULL", order.ID, order.CodeRevision, order.UpstreamOrderNo).
			Where("status <> ?", "refunded")
		switch progress {
		case "completed", "succeeded", "success":
		default:
			observation = observation.Where("COALESCE(observed_progress, '') = ?", order.ObservedProgress)
		}
		err := observation.
			Where("COALESCE(observed_progress, '') <> ?", progress).
			UpdateColumn("observed_progress", progress).Error
		if err != nil {
			return err
		}
	}
	orderID := order.LocalOrderID
	if code == "" || progress == "" || progress == "unused" {
		return nil
	}
	return s.db.WithContext(ctx).Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}).
		Model(&lifecycleFulfillmentRecord{}).
		Where("order_id = ? AND payload = ? AND redemption_progress = ?", orderID, code, "unused").
		UpdateColumn("redemption_progress", "no_longer_unused").Error
}
