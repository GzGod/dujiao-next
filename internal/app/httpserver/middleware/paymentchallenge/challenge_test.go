package paymentchallenge

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func configureGate(t *testing.T) {
	t.Helper()
	t.Setenv("PAYMENT_TURNSTILE_WIDGETS", "")
	t.Setenv("PAYMENT_TURNSTILE_SITE_KEY", "public-key")
	t.Setenv("PAYMENT_TURNSTILE_SECRET_KEY", "private-key")
	t.Setenv("PAYMENT_IMAGE_CAPTCHA", "")
}

func gateRequest(g Gate, method, path, token string) *httptest.ResponseRecorder {
	router := gin.New()
	router.Use(g.Guard)
	router.GET("/api/v1/public/payment-challenge", g.Challenge)
	if method == http.MethodPost {
		router.POST(path, func(c *gin.Context) { c.Status(http.StatusNoContent) })
	}
	req := httptest.NewRequest(method, "https://Shop.Example:443"+path+"?x=1", nil)
	req.Header.Set("X-Payment-Turnstile", token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestPaymentChallengeRouteBoundary(t *testing.T) {
	configureGate(t)
	g := New()
	for _, path := range []string{"/guest/orders", "/orders", "/orders/create-and-pay", "/guest/orders/create-and-pay",
		"/payments", "/guest/payments", "/wallet/recharge", "/public/gpt-upgrade/pay"} {
		if w := gateRequest(g, "POST", "/api/v1"+path, ""); w.Code != http.StatusForbidden {
			t.Errorf("%s missing token: %d", path, w.Code)
		}
	}
	for _, path := range []string{"/payments/callback", "/payments/webhook/stripe", "/hooks/gptget-upgrade",
		"/payments/123/capture", "/payments/gm-cashier", "/guest/orders/preview", "/orders/preview", "/channel/payments"} {
		if w := gateRequest(g, "POST", "/api/v1"+path, ""); w.Code != http.StatusNoContent {
			t.Errorf("%s should remain unaffected: %d", path, w.Code)
		}
	}
}

func TestPaymentChallengeConfiguration(t *testing.T) {
	configureGate(t)
	g := New()
	get := func() *httptest.ResponseRecorder {
		return gateRequest(g, "GET", "/api/v1/public/payment-challenge", "")
	}
	post := func() int { return gateRequest(g, "POST", "/api/v1/guest/orders", "").Code }
	w := get()
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "private-key") || !strings.Contains(w.Body.String(), "public-key") {
		t.Fatal("unexpected public challenge configuration")
	}
	t.Setenv("PAYMENT_TURNSTILE_SECRET_KEY", "")
	if get().Code != 503 || post() != 503 {
		t.Fatal("partial configuration did not fail closed")
	}
	t.Setenv("PAYMENT_TURNSTILE_SITE_KEY", "")
	if post() != 204 || !strings.Contains(get().Body.String(), `"enabled":false`) {
		t.Fatal("disabled gate should preserve checkout")
	}
	t.Setenv("PAYMENT_IMAGE_CAPTCHA", "1")
	if post() != 403 {
		t.Fatal("image-only challenge was bypassed")
	}
	t.Setenv("PAYMENT_IMAGE_CAPTCHA", "")
	t.Setenv("PAYMENT_TURNSTILE_WIDGETS", `[{"hosts":["another.example"],"site_key":"second","secret_key":"second-secret"}]`)
	if get().Code != 503 || post() != 503 {
		t.Fatal("unmatched tenant must not silently disable the challenge")
	}
	t.Setenv("PAYMENT_TURNSTILE_WIDGETS", `[{"hosts":["shop.example"],"site_key":"mapped","secret_key":"other-secret"}]`)
	if !strings.Contains(get().Body.String(), `"site_key":"mapped"`) || post() != 403 {
		t.Fatal("matching tenant must use its own challenge")
	}
}

type verifyTransport func(*http.Request) (*http.Response, error)

func (f verifyTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPaymentChallengeSiteverify(t *testing.T) {
	configureGate(t)
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"accepted", `{"success":true,"action":"payment","hostname":"shop.example"}`, 204},
		{"replay", `{"success":false,"error-codes":["timeout-or-duplicate"]}`, 403},
		{"other-site", `{"success":true,"action":"payment","hostname":"other.example"}`, 403},
		{"other-action", `{"success":true,"action":"login","hostname":"shop.example"}`, 403},
		{"malformed", "{", 503},
		{"unavailable", "", 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := New()
			g.client.Transport = verifyTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method != "POST" || r.URL.String() != siteverifyURL || r.PostFormValue("secret") != "private-key" || r.PostFormValue("response") != "proof" {
					t.Error("incorrect siteverify request")
				}
				if tc.body == "" {
					return nil, errors.New("connection refused")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})
			if w := gateRequest(g, "POST", "/api/v1/payments", "proof"); w.Code != tc.want {
				t.Errorf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
}
