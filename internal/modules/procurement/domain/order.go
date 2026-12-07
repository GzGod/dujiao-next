package domain

import (
	"strings"
	"time"

	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
)

const PayloadPreviewMaxLines = 100

// Order 是采购上下文的聚合根。
type Order struct {
	ObservedProgress          string       `gorm:"size:64" json:"observed_progress,omitempty"`
	BillClearedAt             *time.Time   `json:"-"`
	AfterSaleAdminID          uint         `gorm:"not null;default:0" json:"after_sale_admin_id,omitempty"`
	AfterSaleReviewRemark     string       `gorm:"type:text" json:"after_sale_review_remark,omitempty"`
	AfterSaleKind             string       `gorm:"type:varchar(16);not null;default:''" json:"after_sale_kind,omitempty"`
	AfterSaleRequestID        string       `gorm:"type:varchar(64);not null;default:''" json:"after_sale_request_id,omitempty"`
	AfterSaleState            string       `gorm:"type:varchar(24);not null;default:''" json:"after_sale_state,omitempty"`
	AfterSaleReason           string       `gorm:"type:text" json:"after_sale_reason,omitempty"`
	AfterSaleExpectedRevision int          `gorm:"not null;default:0" json:"after_sale_expected_revision,omitempty"`
	CodeRevision              int          `gorm:"not null;default:0" json:"code_revision,omitempty"`
	ID                        uint         `gorm:"primarykey" json:"id"`
	ConnectionID              uint         `gorm:"index;not null" json:"connection_id"`
	LocalOrderID              uint         `gorm:"index;not null" json:"local_order_id"`
	LocalOrderNo              string       `gorm:"type:varchar(64);index" json:"local_order_no"`
	UpstreamOrderID           uint         `json:"-"`
	UpstreamOrderNo           string       `gorm:"type:varchar(64);index" json:"upstream_order_no,omitempty"`
	Status                    string       `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`
	UpstreamAmount            money.Amount `gorm:"type:decimal(20,2);not null;default:0" json:"upstream_amount"`
	UpstreamCurrency          string       `gorm:"type:varchar(10);not null;default:''" json:"upstream_currency"`
	LocalSellAmount           money.Amount `gorm:"type:decimal(20,2);not null;default:0" json:"local_sell_amount"`
	Currency                  string       `gorm:"type:varchar(10);not null" json:"currency"`
	ErrorMessage              string       `gorm:"type:text" json:"error_message,omitempty"`
	RetryCount                int          `gorm:"not null;default:0" json:"retry_count"`
	NextRetryAt               *time.Time   `gorm:"index" json:"next_retry_at,omitempty"`
	UpstreamPayload           string       `gorm:"type:text" json:"upstream_payload,omitempty"`
	UpstreamPayloadLineCount  int          `gorm:"-" json:"upstream_payload_line_count"`
	TraceID                   string       `gorm:"type:varchar(64);index" json:"trace_id"`
	CreatedAt                 time.Time    `gorm:"index" json:"created_at"`
	UpdatedAt                 time.Time    `gorm:"index" json:"updated_at"`
	DeletedAt                 *time.Time   `gorm:"index" json:"-"`

	Connection             *siteconnectiondomain.Connection `gorm:"foreignKey:ConnectionID" json:"connection,omitempty"`
	LocalOrder             *LocalOrder                      `gorm:"-" json:"local_order,omitempty"`
	LocalOrderReference    *LocalOrderReference             `gorm:"foreignKey:LocalOrderID;references:ID;constraint:fk_procurement_orders_local_order,OnUpdate:NO ACTION,OnDelete:NO ACTION" json:"-"`
	ParentOrderNo          string                           `gorm:"-" json:"parent_order_no,omitempty"`
	UpstreamRefundRecords  []jsonmap.JSON                   `gorm:"-" json:"upstream_refund_records,omitempty"`
	UpstreamRefundedAmount string                           `gorm:"-" json:"upstream_refunded_amount,omitempty"`
}

// LocalOrderReference only carries cross-context relationship metadata for
// schema migration. Procurement application code consumes LocalOrder snapshots.
type LocalOrderReference struct {
	ID uint `gorm:"primarykey"`
}

func (LocalOrderReference) TableName() string { return "orders" }

func (Order) TableName() string { return "procurement_orders" }

func (o *Order) TruncateUpstreamPayload(maxLines int) {
	if o == nil || o.UpstreamPayload == "" {
		return
	}
	lines := strings.Split(o.UpstreamPayload, "\n")
	o.UpstreamPayloadLineCount = len(lines)
	if len(lines) > maxLines {
		o.UpstreamPayload = strings.Join(lines[:maxLines], "\n")
	}
}

// LocalOrder 是采购应用读取的订单最小快照，同时保持管理端所需的 JSON 形状。
type LocalOrder struct {
	RiskBlocked    bool             `json:"-"`
	ID             uint             `json:"id"`
	OrderNo        string           `json:"order_no"`
	ParentID       *uint            `json:"parent_id,omitempty"`
	UserID         uint             `json:"user_id,omitempty"`
	GuestEmail     string           `json:"guest_email,omitempty"`
	Status         string           `json:"status"`
	Currency       string           `json:"currency"`
	TotalAmount    money.Amount     `json:"total_amount"`
	RefundedAmount money.Amount     `json:"refunded_amount"`
	Items          []LocalOrderItem `json:"items,omitempty"`
	Children       []LocalOrder     `json:"children,omitempty"`
}

type LocalOrderItem struct {
	ProductID                uint         `json:"product_id"`
	SKUID                    uint         `json:"sku_id"`
	Title                    jsonmap.JSON `json:"title"`
	SKUSnapshot              jsonmap.JSON `json:"sku_snapshot"`
	CostPrice                money.Amount `json:"cost_price"`
	Quantity                 int          `json:"quantity"`
	TotalPrice               money.Amount `json:"total_price"`
	FulfillmentType          string       `json:"fulfillment_type"`
	ManualFormSubmissionJSON jsonmap.JSON `json:"manual_form_submission"`
}

// ReleaseBatch records an upstream release observation. A recorded batch alone
// does not authorize issuing another code or assigning another customer.
type ReleaseBatch struct {
	ID                uint   `gorm:"primaryKey"`
	ConnectionID      uint   `gorm:"not null;uniqueIndex:idx_supplier_release_batch"`
	UpstreamOrderNo   string `gorm:"size:64;not null;uniqueIndex:idx_supplier_release_batch"`
	Generation        int    `gorm:"not null;uniqueIndex:idx_supplier_release_batch"`
	ProcurementID     uint   `gorm:"not null;index"`
	UpstreamSKUID     uint   `gorm:"column:upstream_sku_id;not null;default:0;index"`
	ReleaseReason     string `gorm:"size:64"`
	RedemptionVersion int    `gorm:"not null"`
	Status            string `gorm:"size:24;not null;default:'available';index"` // available, claimed, refunded
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (ReleaseBatch) TableName() string { return "procurement_release_batches" }

// RedemptionAlias maps a customer-facing alias code (A1, A2, ...) to an upstream
// procurement order and release generation. RawCode is never exposed to browsers.
type RedemptionAlias struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	AliasCode         string     `gorm:"size:80;not null;uniqueIndex" json:"alias_code"`
	ConnectionID      uint       `gorm:"not null;uniqueIndex:idx_alias_supplier_gen" json:"connection_id"`
	UpstreamOrderNo   string     `gorm:"size:64;not null;uniqueIndex:idx_alias_supplier_gen" json:"upstream_order_no"`
	ReleaseGeneration int        `gorm:"not null;uniqueIndex:idx_alias_supplier_gen" json:"release_generation"`
	ProcurementID     uint       `gorm:"not null;index" json:"procurement_id"`
	UpstreamSKUID     uint       `gorm:"column:upstream_sku_id;not null;default:0;index" json:"upstream_sku_id"`
	LocalOrderID      uint       `gorm:"not null;index" json:"local_order_id"`
	RawCode           string     `gorm:"size:128;not null" json:"-"`
	Status            string     `gorm:"size:24;not null;default:'active';index" json:"status"` // active, revoked, consumed, refunded
	ReleaseReason     string     `gorm:"size:64" json:"release_reason,omitempty"`
	RevokedAt         *time.Time `json:"revoked_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (RedemptionAlias) TableName() string { return "procurement_redemption_aliases" }
