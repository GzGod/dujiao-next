package orderwiring

import (
	"github.com/dujiao-next/internal/app/container"
	"github.com/dujiao-next/internal/logger"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	ordertransport "github.com/dujiao-next/internal/modules/order/transport/http"
	"github.com/dujiao-next/internal/platform/database/gormdb"
)

// Handlers contains every order HTTP entrypoint required by the router.
type Handlers struct {
	Admin       *ordertransport.AdminHandler
	AdminRefund *ordertransport.AdminRefundHandler
	User        *ordertransport.UserHandler
	Guest       *ordertransport.GuestHandler
	Preview     *ordertransport.PreviewHandler
	Create      *ordertransport.CreateHandler
}

// New assembles order transports and their composition-boundary adapters.
func New(c *container.Container) Handlers {
	return Handlers{
		Admin: ordertransport.NewAdminHandler(
			orderAdminQueryAdapter{orders: c.OrderService},
			orderAdminUserAdapter{users: c.UserStore},
			orderAdminCouponAdapter{coupons: c.CouponRepo},
			orderAdminPromotionAdapter{promotions: c.PromotionRepo},
			orderAdminPaymentAdapter{payments: c.PaymentStore},
			orderAdminPaymentChannelAdapter{channels: c.PaymentChannelStore},
		).WithUpgrades(loadUpgradeSummaries),
		AdminRefund: NewAdminRefundHandler(c),
		User: ordertransport.NewUserHandler(
			orderUserQueryAdapter{orders: c.OrderService},
			orderUserPaymentChannelAdapter{payments: c.PaymentService},
			orderUserRefundRecordAdapter{records: c.OrderStore},
			orderUserLookupAdapter{users: c.UserStore},
		).WithPaymentProofs(orderPaymentProofAdapter{payments: c.PaymentStore}),
		Guest: ordertransport.NewGuestHandler(
			orderGuestQueryAdapter{orders: c.OrderService},
			orderUserPaymentChannelAdapter{payments: c.PaymentService},
			orderUserRefundRecordAdapter{records: c.OrderStore},
		).WithPaymentProofs(orderPaymentProofAdapter{payments: c.PaymentStore}),
		Preview: ordertransport.NewPreviewHandler(
			orderPreviewAdapter{orders: c.OrderService},
		),
		Create: ordertransport.NewCreateHandler(
			orderCreateAdapter{orders: c.OrderService},
			orderUserPaymentChannelAdapter{payments: c.PaymentService},
			orderGuestCreateCaptchaAdapter{captcha: c.CaptchaService},
			orderPaymentCreatorAdapter{payments: c.PaymentService},
		),
	}
}

// NewAdminRefundHandler exposes the focused refund composition for integration
// tests and command surfaces that do not need the complete order handler set.
func NewAdminRefundHandler(c *container.Container) *ordertransport.AdminRefundHandler {
	refunds := orderAdminRefundAdapter{refunds: c.OrderRefundService}
	h := ordertransport.NewAdminRefundHandler(
		refunds,
		refunds,
		orderAdminWalletRefundAdapter{refunds: c.OrderRefundService},
		orderAdminOrderLookupAdapter{orders: c.OrderStore},
		orderAdminStatusEmailAdapter{queue: c.QueueClient},
	)
	if c != nil && c.ProcurementOrderService != nil {
		procSvc := c.ProcurementOrderService
		h.OnOrderRefunded = func(order *orderdomain.Order) {
			if order == nil {
				return
			}
			orderNos := make([]string, 0, 1+len(order.Children))
			if order.OrderNo != "" {
				orderNos = append(orderNos, order.OrderNo)
			}
			for _, child := range order.Children {
				if child.OrderNo != "" {
					orderNos = append(orderNos, child.OrderNo)
				}
			}
			for _, no := range orderNos {
				proc, err := procSvc.GetByLocalOrderNo(no)
				if err != nil || proc == nil {
					continue
				}
				if proc.Status != "accepted" && proc.Status != "fulfilled" {
					continue
				}
				if cancelErr := procSvc.CancelManual(proc.ID); cancelErr != nil {
					logger.Warnw("order_refund_upstream_cancel_failed",
						"order_no", no,
						"procurement_order_id", proc.ID,
						"upstream_order_no", proc.UpstreamOrderNo,
						"error", cancelErr,
					)
				} else {
					logger.Infow("order_refund_upstream_canceled",
						"order_no", no,
						"procurement_order_id", proc.ID,
						"upstream_order_no", proc.UpstreamOrderNo,
					)
				}
			}
		}
	}
	return h
}

func loadUpgradeSummaries(ids []uint) (map[uint]*ordertransport.UpgradeSummary, error) {
	var rows []ordertransport.UpgradeSummary
	err := gormdb.DB.Table("gpt_upgrade_orders u").Joins("JOIN orders o ON o.id=u.local_order_id AND o.order_no=u.local_order_no").Select("u.local_order_id,u.current_label,u.target_label,u.progress_status,u.supply_price").Where("u.local_order_id IN ?", ids).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uint]*ordertransport.UpgradeSummary, len(rows))
	for i := range rows {
		result[rows[i].LocalOrderID] = &rows[i]
	}
	return result, nil
}
