package application

import (
	"errors"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
)

func TestSupportsBlindWebhookCandidateMatching(t *testing.T) {
	cases := []struct {
		channelType string
		want        bool
	}{
		{constants.PaymentChannelTypeWechat, true},
		{constants.PaymentChannelTypeStripe, true},
		{constants.PaymentChannelTypePaypal, false},
		{constants.PaymentChannelTypeAlipay, false},
		{"", false},
		{"  WECHAT  ", true},
	}
	for _, tc := range cases {
		if got := supportsBlindWebhookCandidateMatching(tc.channelType); got != tc.want {
			t.Fatalf("channelType=%q: got %v, want %v", tc.channelType, got, tc.want)
		}
	}
}

// TestHandleWechatWebhookFallbackNoCandidate 验证 channel_id 为 0 且没有任何 active wechat
// channel 时,wechat webhook 返回 ErrPaymentChannelNotFound(而非 ErrPaymentInvalid);
// 这是相对 67bbc47 重构后回归行为(硬性拒绝 channel_id==0)的关键修复。
func TestHandleWechatWebhookFallbackNoCandidate(t *testing.T) {
	svc, _ := setupPaymentServiceWalletTest(t)

	_, _, err := svc.HandleWechatWebhook(WebhookCallbackInput{
		ChannelID: 0,
		Body:      []byte(`{"resource":{}}`),
		Headers:   map[string]string{},
	})
	if !errors.Is(err, ErrPaymentChannelNotFound) {
		t.Fatalf("expected ErrPaymentChannelNotFound for empty wechat candidate list, got: %v", err)
	}
}

// TestHandlePaypalWebhookRequiresChannelID 验证 paypal webhook 必须带 channel_id,
// 不具备盲匹配能力;channel_id==0 直接走 ErrPaymentInvalid。
func TestHandlePaypalWebhookRequiresChannelID(t *testing.T) {
	svc, _ := setupPaymentServiceWalletTest(t)

	_, _, err := svc.HandlePaypalWebhook(WebhookCallbackInput{
		ChannelID: 0,
		Body:      []byte(`{}`),
		Headers:   map[string]string{},
	})
	if !errors.Is(err, ErrPaymentInvalid) {
		t.Fatalf("expected ErrPaymentInvalid for paypal without channel_id, got: %v", err)
	}
}

func TestCallbackReferenceBinding(t *testing.T) {
	for _, provider := range []string{constants.PaymentProviderXorpay, constants.PaymentProviderEpusdt, constants.PaymentProviderOkpay} {
		for _, refs := range [][2]string{{"", "first"}, {"first", "first"}, {"first", "other"}, {"first", ""}} {
			payment := &paymentdomain.Payment{ProviderType: provider, ProviderRef: refs[0]}
			input := PaymentCallbackInput{ProviderRef: refs[1]}
			wantConflict := provider != constants.PaymentProviderOkpay && refs[1] == "other"
			if err := validateCallbackPaymentFacts(payment, "", constants.PaymentStatusPending, input); (err != nil) != wantConflict {
				t.Fatalf("%s %v: %v", provider, refs, err)
			}
		}
	}
}

func TestCallbackReferenceWrites(t *testing.T) {
	for _, provider := range []string{constants.PaymentProviderXorpay, constants.PaymentProviderEpusdt} {
		for _, fillOnly := range []bool{true, false} {
			p := &paymentdomain.Payment{ProviderType: provider, ProviderRef: "  "}
			if !updateCallbackReference(p, "  first  ", fillOnly) || p.ProviderRef != "first" {
				t.Fatal("first reference not normalized")
			}
			for _, ref := range []string{"   ", " first ", "other"} {
				if updateCallbackReference(p, ref, fillOnly) || p.ProviderRef != "first" {
					t.Fatal("existing reference overwritten")
				}
			}
		}
	}
}

func TestUnpaidEmailCorrection(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name, email, status string
		paid                *time.Time
		offset              time.Duration
		want                bool
	}{
		{"one edit", "buyer58@example.com", constants.OrderStatusPendingPayment, nil, -time.Minute, true},
		{"two edits", "buyer47@example.com", constants.OrderStatusPendingPayment, nil, -time.Minute, false},
		{"different domain", "buyer58@example.net", constants.OrderStatusPendingPayment, nil, -time.Minute, false},
		{"previously paid", "buyer58@example.com", constants.OrderStatusCanceled, &now, -time.Minute, false},
		{"fulfilled", "buyer58@example.com", constants.OrderStatusDelivered, nil, -time.Minute, false},
		{"later order", "buyer58@example.com", constants.OrderStatusPendingPayment, nil, time.Minute, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prior := orderdomain.Order{GuestEmail: tc.email, Status: tc.status, PaidAt: tc.paid, CreatedAt: now.Add(tc.offset)}
			if got := unpaidEmailCorrection(now, "buyer59@example.com", prior); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
