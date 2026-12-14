package paymentchallenge

import (
	"context"
	"crypto/rand"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestImageProof(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "https://shop.test/", nil)
	id := rand.Text()
	c.Request.Header.Set("X-Payment-Image-Id", id)
	key := imageKey(c, id)
	present := true
	take := func(_ context.Context, k string, out interface{}) (bool, error) {
		if k != key || !present {
			return false, nil
		}
		present = false
		*out.(*string) = "023456"
		return true, nil
	}
	c.Request.Header.Set("X-Payment-Image-Answer", "023456")
	c.Request.Host = "other.test"
	if verifyImage(c, take) {
		t.Fatal("cross domain")
	}
	c.Request.Host = "shop.test"
	if !verifyImage(c, take) || verifyImage(c, take) {
		t.Fatal("expected single use")
	}
	present = true
	c.Request.Header.Set("X-Payment-Image-Answer", "wrong")
	if verifyImage(c, take) || present {
		t.Fatal("wrong answer must consume")
	}
}

func TestPaymentWidgetGroups(t *testing.T) {
	t.Setenv("PAYMENT_TURNSTILE_SITE_KEY", "fallback")
	t.Setenv("PAYMENT_TURNSTILE_WIDGETS", `[{"hosts":["a.test","b.test"],"site_key":"s","secret_key":"k"}]`)
	if a, b := widgetKeys("B.test:443"); a != "s" || b != "k" {
		t.Fatal("bad mapping")
	}
	if a, b := widgetKeys("notb.test"); a != "" || b != "" {
		t.Fatal("unexpected fallback")
	}
	t.Setenv("PAYMENT_TURNSTILE_WIDGETS", "invalid")
	if a, b := widgetKeys("a.test"); !widgetsConfigured() || a != "" || b != "" {
		t.Fatal("invalid config must fail closed")
	}
}
