package contract

import (
	"context"
	"errors"
	"strings"
	"time"

	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// ErrReleaseBatchUnavailable indicates that a batch was already claimed or refunded.
var ErrReleaseBatchUnavailable = errors.New("release batch unavailable")

type ListFilter struct {
	SkipRefundSync  bool
	AfterSaleState  string
	ConnectionID    uint
	Status          string
	LocalOrderNo    string
	UpstreamOrderNo string
	CreatedFrom     *time.Time
	CreatedTo       *time.Time
	Page            int
	PageSize        int
}

type Fulfillment struct {
	Type         string
	Status       string
	Payload      string
	DeliveryData jsonmap.JSON
	DeliveredAt  *time.Time
}

// HasContent distinguishes a delivery from a status-only callback. Automatic
// card deliveries require the actual payload, even if metadata is supplied.
func (f *Fulfillment) HasContent() bool {
	if f == nil {
		return false
	}
	if strings.TrimSpace(f.Payload) != "" {
		return true
	}
	if f.Type == "auto" {
		return false
	}
	for _, value := range f.DeliveryData {
		if containsDeliveryText(value) {
			return true
		}
	}
	return false
}

func containsDeliveryText(value any) bool {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) != ""
	case map[string]any:
		for key, nested := range v {
			if key != "key" && containsDeliveryText(nested) {
				return true
			}
		}
	case []any:
		for _, nested := range v {
			if containsDeliveryText(nested) {
				return true
			}
		}
	}
	return false
}

type CreateOrderRequest struct {
	SKUID             uint
	Quantity          int
	ManualFormData    jsonmap.JSON
	DownstreamOrderNo string
	TraceID           string
	CallbackURL       string
}

type CreateOrderResult struct {
	OK           bool
	OrderID      uint
	OrderNo      string
	Status       string
	Amount       string
	Currency     string
	ErrorCode    string
	ErrorMessage string
}

type UpstreamOrder struct {
	OrderID        uint
	OrderNo        string
	Status         string
	Amount         string
	RefundedAmount string
	Currency       string
	Fulfillment    *Fulfillment
	RefundRecords  []jsonmap.JSON
}

type UpstreamConnection interface {
	CallbackURL() string
	RetryMax() int
	RetryIntervals() string
	CreateOrder(ctx context.Context, request CreateOrderRequest) (*CreateOrderResult, error)
	// GetOrder 查询上游订单；orderNo 供只认字符串单号的协议（如 gptget）使用，其它协议按 orderID 查询。
	GetOrder(ctx context.Context, orderID uint, orderNo string) (*UpstreamOrder, error)
	CancelOrder(ctx context.Context, orderID uint) error
}

// UseCase 是支付、HTTP、上游回调与 Worker 共享的正式采购应用契约。
type UseCase interface {
	CreateForOrder(orderID uint) error
	SubmitToUpstream(procurementOrderID uint) error
	PollUpstreamStatus(procurementOrderID uint) error
	SyncAcceptedOrders()
	HandleUpstreamCallback(procurementOrderID uint, upstreamStatus string, fulfillment *Fulfillment) error
	GetByID(id uint) (*procurementdomain.Order, error)
	GetByLocalOrderNo(localOrderNo string) (*procurementdomain.Order, error)
	List(filter ListFilter) ([]procurementdomain.Order, int64, error)
	StatsByStatus(filter ListFilter) (map[string]int64, error)
	FillParentOrderNo(order *procurementdomain.Order)
	RetryManual(id uint) error
	CancelManual(id uint) error
}

// OrderNoCanceler is an optional cancellation capability for string-order protocols.
type OrderNoCanceler interface {
	CancelOrderByNo(ctx context.Context, orderID uint, orderNo, requestID string) error
}

// LivePriceFetcher fetches the latest live upstream unit price for a SKU when price_changed occurs.
type LivePriceFetcher interface {
	FetchLiveSKUPrice(ctx context.Context, upstreamSKUID uint) (price string, currency string, err error)
}

// RedemptionState separates customer redemption from financial settlement.
type RedemptionPause struct {
	Status         string `json:"status"`
	RecoveryStatus string `json:"recovery_status"`
}

type RedemptionState struct {
	CodeValid         bool   `json:"code_valid"`
	ReleaseGeneration int    `json:"release_generation,omitempty"`
	ReleaseReason     string `json:"release_reason,omitempty"`
	ReleaseMode       string `json:"release_mode,omitempty"`
	RedemptionVersion int    `json:"redemption_version,omitempty"`
	CanRetry          bool   `json:"can_retry,omitempty"`
	ActionRequired    string `json:"action_required,omitempty"`
	ActionMessage     string `json:"action_message,omitempty"`
	FailureReason     string `json:"failure_reason,omitempty"`

	ReleaseStatus string           `json:"release_status,omitempty"`
	Pause         *RedemptionPause `json:"pause,omitempty"`
	Code          string           `json:"-"`
	Revision      int              `json:"code_revision"`
	CanReplace    bool             `json:"can_replace"`
	CanRefund     bool             `json:"can_refund"`
	Progress      string           `json:"progress_status"`
	Financial     string           `json:"financial_status"`
}

// RedemptionRetryRequest represents a signed POST /orders/:order_no/retry payload
// to claim a released batch for a new customer account.
type RedemptionRetryRequest struct {
	RequestID         string `json:"request_id"`
	ReleaseGeneration int    `json:"release_generation"`
	RedemptionVersion int    `json:"redemption_version"`
	Session           string `json:"session"`
	Email             string `json:"email"`
	Consent           bool   `json:"consent"`
}

// RedemptionRetryResult represents the response from POST /orders/:order_no/retry.
type RedemptionRetryResult struct {
	RetrySubmitted    bool             `json:"retry_submitted"`
	RedemptionReceipt string           `json:"redemption_receipt,omitempty"`
	ReceiptMaxAge     int              `json:"receipt_max_age,omitempty"`
	State             *RedemptionState `json:"state,omitempty"`
}
