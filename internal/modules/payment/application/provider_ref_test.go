package application

import (
	"github.com/dujiao-next/internal/constants"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	"testing"
)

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
