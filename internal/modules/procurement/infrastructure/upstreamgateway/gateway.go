package upstreamgateway

import (
	"context"
	"errors"
	"fmt"

	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/upstream"
)

type Provider interface {
	GetByID(id uint) (*siteconnectiondomain.Connection, error)
	GetAdapter(connection *siteconnectiondomain.Connection) (upstream.Adapter, error)
}

type Gateway struct {
	provider Provider
}

var _ procurementcontract.ConnectionProvider = (*Gateway)(nil)

func New(provider Provider) *Gateway {
	if provider == nil {
		panic("procurement upstream gateway: provider is nil")
	}
	return &Gateway{provider: provider}
}

func (g *Gateway) Open(connectionID uint) (procurementcontract.UpstreamConnection, error) {
	connection, err := g.provider.GetByID(connectionID)
	if err != nil || connection == nil {
		return nil, err
	}
	adapter, err := g.provider.GetAdapter(connection)
	if err != nil {
		return nil, err
	}
	return &session{connection: connection, adapter: adapter}, nil
}

type session struct {
	connection *siteconnectiondomain.Connection
	adapter    upstream.Adapter
}

var _ procurementcontract.UpstreamConnection = (*session)(nil)

func (s *session) CallbackURL() string    { return s.connection.CallbackURL }
func (s *session) RetryMax() int          { return s.connection.RetryMax }
func (s *session) RetryIntervals() string { return s.connection.RetryIntervals }

func (s *session) FetchLiveSKUPrice(ctx context.Context, upstreamSKUID uint) (string, string, error) {
	for page := 1; page <= 5; page++ {
		res, err := s.adapter.ListProducts(ctx, upstream.ListProductsOpts{Page: page, PageSize: 100})
		if err != nil {
			return "", "", err
		}
		if res == nil || len(res.Items) == 0 {
			break
		}
		for _, p := range res.Items {
			for _, sku := range p.SKUs {
				if sku.ID == upstreamSKUID {
					return sku.PriceAmount, p.Currency, nil
				}
			}
		}
		if len(res.Items) < 100 {
			break
		}
	}
	return "", "", fmt.Errorf("upstream sku %d not found in catalog", upstreamSKUID)
}

func (s *session) CreateOrder(ctx context.Context, request procurementcontract.CreateOrderRequest) (*procurementcontract.CreateOrderResult, error) {
	result, err := s.adapter.CreateOrder(ctx, upstream.CreateUpstreamOrderReq{
		SKUID: request.SKUID, Quantity: request.Quantity, ManualFormData: request.ManualFormData,
		DownstreamOrderNo: request.DownstreamOrderNo, TraceID: request.TraceID, CallbackURL: request.CallbackURL,
	})
	if err != nil {
		return nil, err
	}
	return &procurementcontract.CreateOrderResult{
		OK: result.OK, OrderID: result.OrderID, OrderNo: result.OrderNo,
		Status: result.Status, Amount: result.Amount, Currency: result.Currency,
		ErrorCode: result.ErrorCode, ErrorMessage: result.ErrorMessage,
	}, nil
}

func (s *session) GetOrder(ctx context.Context, orderID uint, orderNo string) (*procurementcontract.UpstreamOrder, error) {
	var detail *upstream.UpstreamOrderDetail
	var err error
	if byNo, ok := s.adapter.(upstream.OrderNoQuerier); ok && orderNo != "" {
		detail, err = byNo.GetOrderByNo(ctx, orderNo)
	} else {
		detail, err = s.adapter.GetOrder(ctx, orderID)
	}
	if err != nil {
		return nil, err
	}
	result := &procurementcontract.UpstreamOrder{
		OrderID: detail.OrderID, OrderNo: detail.OrderNo, Status: detail.Status,
		Amount: detail.Amount, RefundedAmount: detail.RefundedAmount,
		Currency: detail.Currency, RefundRecords: detail.RefundRecords,
	}
	if detail.Fulfillment != nil {
		result.Fulfillment = fromUpstreamFulfillment(detail.Fulfillment)
	}
	return result, nil
}

func (s *session) CancelOrder(ctx context.Context, orderID uint) error {
	err := s.adapter.CancelOrder(ctx, orderID)
	if errors.Is(err, upstream.ErrUpstreamCancelNotAllowed) {
		return fmt.Errorf("%w: %v", procurementcontract.ErrUpstreamCancelRefused, err)
	}
	return err
}

func fromUpstreamFulfillment(value *upstream.UpstreamFulfillment) *procurementcontract.Fulfillment {
	if value == nil {
		return nil
	}
	return &procurementcontract.Fulfillment{
		Type: value.Type, Status: value.Status, Payload: value.Payload,
		DeliveryData: value.DeliveryData, DeliveredAt: value.DeliveredAt,
	}
}

func (s *session) CancelOrderByNo(ctx context.Context, orderID uint, orderNo, requestID string) error {
	if byNo, ok := s.adapter.(upstream.OrderNoCanceler); ok {
		err := byNo.CancelOrderByNo(ctx, orderNo, requestID)
		if errors.Is(err, upstream.ErrUpstreamCancelNotAllowed) {
			return fmt.Errorf("%w: %v", procurementcontract.ErrUpstreamCancelRefused, err)
		}
		return err
	}
	return s.CancelOrder(ctx, orderID)
}

func (s *session) Protocol() string {
	if s.connection == nil {
		return ""
	}
	return s.connection.Protocol
}

type pilotAdapter interface {
	InspectRedemption(context.Context, string) (*procurementcontract.RedemptionState, error)
	HasRedemptionOperation(context.Context, string) (bool, error)
	CheckCodeStatus(context.Context, string) (*procurementcontract.RedemptionState, error)
	RetryRedemption(context.Context, string, procurementcontract.RedemptionRetryRequest) (*procurementcontract.RedemptionRetryResult, error)
}

func (s *session) InspectRedemption(ctx context.Context, orderNo string) (*procurementcontract.RedemptionState, error) {
	if p, ok := s.adapter.(pilotAdapter); ok {
		return p.InspectRedemption(ctx, orderNo)
	}
	return nil, errors.New("redemption inspect unsupported")
}

func (s *session) HasRedemptionOperation(ctx context.Context, operation string) (bool, error) {
	if p, ok := s.adapter.(pilotAdapter); ok {
		return p.HasRedemptionOperation(ctx, operation)
	}
	return false, nil
}

func (s *session) CheckCodeStatus(ctx context.Context, code string) (*procurementcontract.RedemptionState, error) {
	if p, ok := s.adapter.(pilotAdapter); ok {
		return p.CheckCodeStatus(ctx, code)
	}
	return nil, errors.New("code status unsupported")
}

func (s *session) RetryRedemption(ctx context.Context, orderNo string, req procurementcontract.RedemptionRetryRequest) (*procurementcontract.RedemptionRetryResult, error) {
	if p, ok := s.adapter.(pilotAdapter); ok {
		return p.RetryRedemption(ctx, orderNo, req)
	}
	return nil, errors.New("redemption retry unsupported")
}
