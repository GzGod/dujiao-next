package application

import (
	"github.com/dujiao-next/internal/constants"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"testing"
	"time"
)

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
