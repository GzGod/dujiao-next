package orderhttp

import (
	"errors"
	"fmt"
	"strings"
	"time"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	riskcontract "github.com/dujiao-next/internal/modules/orderrisk/contract"

	coupondomain "github.com/dujiao-next/internal/modules/coupon/domain"

	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/shopspring/decimal"

	"github.com/gin-gonic/gin"
)

var (
	ErrOrderNotFound         = errors.New("order not found")
	ErrOrderStatusInvalid    = errors.New("order status invalid")
	ErrGuestOrderNotFound    = errors.New("guest order not found")
	ErrOrderCancelNotAllowed = errors.New("order cancel not allowed")
)

// OrderListFilter 管理端订单列表过滤。
type OrderListFilter struct {
	RiskHoldStatus      string
	RiskShadowCandidate bool
	RiskEvaluatedOnly   bool
	RedemptionProgress  string
	IssuedOnly          bool
	Source              string
	NeedInvoiceOnly     bool
	Page                int
	PageSize            int
	UserID              uint
	UserKeyword         string
	Status              string
	OrderNo             string
	GuestEmail          string
	ProductKeyword      string
	CreatedFrom         *time.Time
	CreatedTo           *time.Time
	SortBy              string
	SortOrder           string
}

// OrderQuery 管理端订单查询与状态更新端口。
type OrderQuery interface {
	ListOrdersForAdmin(filter OrderListFilter) ([]orderdomain.Order, int64, error)
	GetOrderForAdmin(orderID uint) (*orderdomain.Order, error)
	UpdateOrderStatus(orderID uint, status string) (*orderdomain.Order, error)
}

// UserDirectory 用户目录端口。
type UserDirectory interface {
	ListByIDs(ids []uint) ([]userdomain.User, error)
	GetByID(id uint) (*userdomain.User, error)
}

// CouponLookup 优惠券查询端口。
type CouponLookup interface {
	GetByID(id uint) (*coupondomain.Coupon, error)
}

// PromotionLookup 活动价查询端口。
type PromotionLookup interface {
	GetByID(id uint) (*promotiondomain.Promotion, error)
}

// PaymentDirectory 支付记录查询端口。
type PaymentDirectory interface {
	ListByOrderID(orderID uint) ([]paymentdomain.Payment, error)
}

// PaymentChannelDirectory 支付渠道查询端口。
type PaymentChannelDirectory interface {
	ListByIDs(ids []uint) ([]paymentdomain.PaymentChannel, error)
}

// AdminHandler 处理后台订单 HTTP。
type UpgradeSummary struct {
	LocalOrderID   uint            `json:"-"`
	CurrentLabel   string          `json:"current_label"`
	TargetLabel    string          `json:"target_label"`
	ProgressStatus string          `json:"progress_status"`
	SupplyPrice    decimal.Decimal `json:"supply_price"`
	GrossMargin    string          `json:"gross_margin"`
}
type UpgradeLookup func([]uint) (map[uint]*UpgradeSummary, error)

func (h *AdminHandler) WithUpgrades(lookup UpgradeLookup) *AdminHandler {
	h.upgrades = lookup
	return h
}
func (h *AdminHandler) upgradeRows(orders []orderdomain.Order) (map[uint]*UpgradeSummary, error) {
	var ids []uint
	for _, o := range orders {
		if strings.HasPrefix(o.OrderNo, "UPG") {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) == 0 || h.upgrades == nil {
		return nil, nil
	}
	return h.upgrades(ids)
}

type AdminHandler struct {
	upgrades   UpgradeLookup
	orders     OrderQuery
	users      UserDirectory
	coupons    CouponLookup
	promotions PromotionLookup
	payments   PaymentDirectory
	channels   PaymentChannelDirectory
}

func NewAdminHandler(
	orders OrderQuery,
	users UserDirectory,
	coupons CouponLookup,
	promotions PromotionLookup,
	payments PaymentDirectory,
	channels PaymentChannelDirectory,
) *AdminHandler {
	if orders == nil || users == nil || coupons == nil || promotions == nil || payments == nil || channels == nil {
		panic("order admin handler: required dependency is nil")
	}
	return &AdminHandler{
		orders:     orders,
		users:      users,
		coupons:    coupons,
		promotions: promotions,
		payments:   payments,
		channels:   channels,
	}
}

// AdminOrderListItem 管理端订单列表返回
type AdminOrderListItem struct {
	Upgrade *UpgradeSummary `json:"upgrade,omitempty"`
	orderdomain.Order
	UserEmail          string `json:"user_email,omitempty"`
	UserDisplayName    string `json:"user_display_name,omitempty"`
	RiskHoldStatus     string `json:"risk_hold_status,omitempty"`
	PaymentChannelType string `json:"payment_channel_type,omitempty"`
	CostAmount         string `json:"cost_amount,omitempty"`
	MyProfitAmount     string `json:"my_profit_amount,omitempty"`
}

// AdminOrderPaymentItem 管理端订单详情中的支付项
type AdminOrderPaymentItem struct {
	paymentdomain.Payment
	ChannelName        string `json:"channel_name"`
	DisplayChannelType string `json:"display_channel_type,omitempty"`
}

// AdminOrderDetail 管理端订单详情返回
type AdminOrderDetail struct {
	Upgrade                *UpgradeSummary        `json:"upgrade,omitempty"`
	QRSaveEmail            string                 `json:"qr_save_email,omitempty"`
	RiskReviewListKinds    []string               `json:"risk_review_list_kinds,omitempty"`
	PaymentRiskEvaluatedAt *time.Time             `json:"payment_risk_evaluated_at,omitempty"`
	RiskHoldStatus         string                 `json:"risk_hold_status,omitempty"`
	PaymentRiskDecision    map[string]interface{} `json:"payment_risk_decision,omitempty"`
	orderdomain.Order
	UserEmail       string                  `json:"user_email,omitempty"`
	UserDisplayName string                  `json:"user_display_name,omitempty"`
	CouponCode      string                  `json:"coupon_code,omitempty"`
	PromotionName   string                  `json:"promotion_name,omitempty"`
	Payments        []AdminOrderPaymentItem `json:"payments,omitempty"`
}

// AdminListOrders 管理端订单列表
func (h *AdminHandler) AdminListOrders(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)

	status := strings.TrimSpace(c.Query("status"))
	userIDRaw := c.Query("user_id")
	userKeyword := strings.TrimSpace(c.Query("user_keyword"))
	orderNo := strings.TrimSpace(c.Query("order_no"))
	guestEmail := strings.TrimSpace(c.Query("guest_email"))

	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	var userID uint
	userID, _ = ginutil.ParseQueryUint(userIDRaw, false)

	productKeyword := strings.TrimSpace(c.Query("product_keyword"))
	sortBy := strings.TrimSpace(c.Query("sort_by"))
	sortOrder := strings.TrimSpace(c.Query("sort_order"))

	riskStatus := ""
	if ginutil.IsSuperAdmin(c) {
		switch status := c.Query("risk_hold_status"); status {
		case "pending_review", "released", "rejected":
			riskStatus = status
		}
	}
	source := strings.TrimSpace(c.Query("source"))
	if source != "main" && source != "reseller" {
		source = ""
	}
	orders, total, err := h.orders.ListOrdersForAdmin(OrderListFilter{
		RiskHoldStatus:      riskStatus,
		RiskShadowCandidate: ginutil.IsSuperAdmin(c) && c.Query("risk_shadow_candidate") == "true",
		RiskEvaluatedOnly:   ginutil.IsSuperAdmin(c) && c.Query("risk_evaluated_only") == "true",
		RedemptionProgress:  c.Query("redemption_progress"),
		IssuedOnly:          c.Query("issued_only") == "true",
		Source:              source,
		NeedInvoiceOnly:     c.Query("need_invoice") == "true",
		Page:                page,
		PageSize:            pageSize,
		UserID:              userID,
		UserKeyword:         userKeyword,
		Status:              status,
		OrderNo:             orderNo,
		GuestEmail:          guestEmail,
		ProductKeyword:      productKeyword,
		CreatedFrom:         createdFrom,
		CreatedTo:           createdTo,
		SortBy:              sortBy,
		SortOrder:           sortOrder,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}

	pagination := response.BuildPagination(page, pageSize, total)
	userMap := map[uint]userdomain.User{}
	userIDs := make([]uint, 0, len(orders))
	seen := map[uint]struct{}{}
	for _, order := range orders {
		if order.UserID == 0 {
			continue
		}
		if _, ok := seen[order.UserID]; ok {
			continue
		}
		seen[order.UserID] = struct{}{}
		userIDs = append(userIDs, order.UserID)
	}
	if len(userIDs) > 0 {
		users, err := h.users.ListByIDs(userIDs)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		for _, user := range users {
			userMap[user.ID] = user
		}
	}

	upgrades, err := h.upgradeRows(orders)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	items := make([]AdminOrderListItem, 0, len(orders))
	isSuper := ginutil.IsSuperAdmin(c)
	for _, order := range orders {
		var email, displayName string
		if user, ok := userMap[order.UserID]; ok {
			email = user.Email
			displayName = user.DisplayName
		}
		var channelType string
		if order.WalletPaidAmount.Decimal.IsPositive() && !order.OnlinePaidAmount.Decimal.IsPositive() {
			channelType = "wallet"
		} else if h.payments != nil {
			if pays, pErr := h.payments.ListByOrderID(order.ID); pErr == nil && len(pays) > 0 {
				for _, p := range pays {
					if p.Status == "success" {
						channelType = paymentDisplayChannelType(p)
						break
					}
				}
				if channelType == "" {
					channelType = paymentDisplayChannelType(pays[0])
				}
			}
		}
		costTotal := decimal.Zero
		if len(order.Children) > 0 {
			for _, ch := range order.Children {
				for _, it := range ch.Items {
					costTotal = costTotal.Add(it.CostPrice.Decimal.Mul(decimal.NewFromInt(int64(it.Quantity))))
				}
			}
		} else {
			for _, it := range order.Items {
				costTotal = costTotal.Add(it.CostPrice.Decimal.Mul(decimal.NewFromInt(int64(it.Quantity))))
			}
		}
		if u := upgrades[order.ID]; u != nil {
			costTotal = u.SupplyPrice
		}
		costTotal = costTotal.Round(2)
		myProfit := order.TotalAmount.Decimal.Sub(costTotal).Sub(order.ResellerProfitAmount.Decimal).Round(2)
		if u := upgrades[order.ID]; u != nil {
			u.GrossMargin = myProfit.StringFixed(2)
		}
		row := AdminOrderListItem{Upgrade: upgrades[order.ID],
			Order:              order,
			UserEmail:          email,
			UserDisplayName:    displayName,
			PaymentChannelType: channelType,
			CostAmount:         costTotal.StringFixed(2),
			MyProfitAmount:     myProfit.StringFixed(2),
		}
		if isSuper {
			row.RiskHoldStatus = order.RiskHoldStatus
		}
		items = append(items, row)
	}

	response.SuccessWithPage(c, items, pagination)
}

// AdminGetOrder 管理端订单详情
func (h *AdminHandler) AdminGetOrder(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}

	order, err := h.orders.GetOrderForAdmin(orderID)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		}
		return
	}
	var email, displayName string
	if order.UserID != 0 {
		user, err := h.users.GetByID(order.UserID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if user != nil {
			email = user.Email
			displayName = user.DisplayName
		}
	}

	var couponCode string
	if order.CouponID != nil && *order.CouponID > 0 {
		coupon, err := h.coupons.GetByID(*order.CouponID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if coupon != nil {
			couponCode = coupon.Code
		}
	}

	var promotionName string
	if order.PromotionID != nil && *order.PromotionID > 0 {
		promotion, err := h.promotions.GetByID(*order.PromotionID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if promotion != nil {
			promotionName = promotion.Name
		}
	}

	promotionNameMap := make(map[uint]string)
	for i := range order.Items {
		item := order.Items[i]
		if item.PromotionID == nil || *item.PromotionID == 0 {
			continue
		}
		promotionID := *item.PromotionID
		if _, ok := promotionNameMap[promotionID]; ok {
			continue
		}
		promotion, err := h.promotions.GetByID(promotionID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if promotion != nil {
			promotionNameMap[promotionID] = promotion.Name
		} else {
			promotionNameMap[promotionID] = ""
		}
	}
	for i := range order.Children {
		for _, item := range order.Children[i].Items {
			if item.PromotionID == nil || *item.PromotionID == 0 {
				continue
			}
			promotionID := *item.PromotionID
			if _, ok := promotionNameMap[promotionID]; ok {
				continue
			}
			promotion, err := h.promotions.GetByID(promotionID)
			if err != nil {
				ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
				return
			}
			if promotion != nil {
				promotionNameMap[promotionID] = promotion.Name
			} else {
				promotionNameMap[promotionID] = ""
			}
		}
	}
	for i := range order.Items {
		item := &order.Items[i]
		if item.PromotionID == nil || *item.PromotionID == 0 {
			continue
		}
		item.PromotionName = promotionNameMap[*item.PromotionID]
	}
	for i := range order.Children {
		for j := range order.Children[i].Items {
			item := &order.Children[i].Items[j]
			if item.PromotionID == nil || *item.PromotionID == 0 {
				continue
			}
			item.PromotionName = promotionNameMap[*item.PromotionID]
		}
	}

	payments, err := h.payments.ListByOrderID(order.ID)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	channelNameMap, err := h.resolvePaymentChannelNames(payments)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	paymentItems := make([]AdminOrderPaymentItem, 0, len(payments))
	for _, payment := range payments {
		paymentItems = append(paymentItems, AdminOrderPaymentItem{
			Payment:            payment,
			ChannelName:        channelNameMap[payment.ChannelID],
			DisplayChannelType: paymentDisplayChannelType(payment),
		})
	}

	order.TruncateFulfillmentPayload()
	upgrades, err := h.upgradeRows([]orderdomain.Order{*order})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	if u := upgrades[order.ID]; u != nil {
		u.GrossMargin = order.TotalAmount.Decimal.Sub(u.SupplyPrice).Sub(order.ResellerProfitAmount.Decimal).StringFixed(2)
	}
	detail := AdminOrderDetail{Upgrade: upgrades[order.ID],
		Order:           *order,
		UserEmail:       email,
		UserDisplayName: displayName,
		CouponCode:      couponCode,
		PromotionName:   promotionName,
		Payments:        paymentItems,
	}
	if ginutil.IsSuperAdmin(c) {
		detail.QRSaveEmail = order.QRSaveEmail
		detail.RiskHoldStatus = order.RiskHoldStatus
		detail.PaymentRiskDecision = order.PaymentRiskDecision
		detail.PaymentRiskEvaluatedAt = order.PaymentRiskEvaluatedAt
		if order.RiskHoldStatus == "pending_review" && order.ParentID == nil {
			values := riskcontract.ReviewListValues(riskcontract.CheckInput{
				ClientIP: order.ClientIP, RiskDeviceHash: order.RiskDeviceHash, UserID: order.UserID,
			})
			for _, kind := range []string{"ip", "cidr", "device_token", "user_id"} {
				if values[kind] != "" {
					detail.RiskReviewListKinds = append(detail.RiskReviewListKinds, kind)
				}
			}
		}
	}
	response.Success(c, detail)
}

func (h *AdminHandler) resolvePaymentChannelNames(payments []paymentdomain.Payment) (map[uint]string, error) {
	channelIDs := make([]uint, 0, len(payments))
	seen := make(map[uint]struct{})
	for _, payment := range payments {
		if payment.ChannelID == 0 {
			continue
		}
		if _, ok := seen[payment.ChannelID]; ok {
			continue
		}
		seen[payment.ChannelID] = struct{}{}
		channelIDs = append(channelIDs, payment.ChannelID)
	}
	result := make(map[uint]string)
	if len(channelIDs) == 0 {
		return result, nil
	}
	channels, err := h.channels.ListByIDs(channelIDs)
	if err != nil {
		return nil, err
	}
	for _, channel := range channels {
		result[channel.ID] = channel.Name
	}
	return result, nil
}

func paymentDisplayChannelType(payment paymentdomain.Payment) string {
	if displayChannelType := strings.TrimSpace(payment.DisplayChannelType); displayChannelType != "" {
		return displayChannelType
	}
	value, ok := payment.ProviderPayload["display_channel_type"]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

// AdminUpdateOrderStatusRequest 管理端更新订单状态请求
type AdminUpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// AdminUpdateOrderStatus 管理端更新订单状态
func (h *AdminHandler) AdminUpdateOrderStatus(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}

	var req AdminUpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	order, err := h.orders.UpdateOrderStatus(orderID, req.Status)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		case errors.Is(err, ErrOrderStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.order_status_invalid", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.order_update_failed", err)
		}
		return
	}

	response.Success(c, order)
}
