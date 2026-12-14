// Package paymentchallenge verifies one challenge per storefront checkout write.
package paymentchallenge

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/gin-gonic/gin"
)

const siteverifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

type Gate struct {
	client *http.Client
}

func New() Gate {
	return Gate{client: &http.Client{
		Timeout:       6 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Required checks the actual Gin route, independent of query parameters or path escaping.
// Gateway callbacks, payment reads, captures and authenticated partner APIs are separate.
func Required(c *gin.Context) bool {
	if c.Request.Method != http.MethodPost {
		return false
	}
	switch c.FullPath() {
	case "/api/v1/orders", "/api/v1/guest/orders",
		"/api/v1/orders/create-and-pay", "/api/v1/guest/orders/create-and-pay",
		"/api/v1/payments", "/api/v1/guest/payments",
		"/api/v1/wallet/recharge", "/api/v1/public/gpt-upgrade/pay":
		return widgetsConfigured() || PaymentImageEnabled()
	}
	return false
}

func challengeHost(c *gin.Context) string {
	if tenant, ok := reseller.TenantFromContext(c.Request.Context()); ok && tenant.Host != "" {
		return reseller.NormalizeHost(tenant.Host)
	}
	return reseller.NormalizeHost(c.Request.Host)
}

func reject(c *gin.Context, status int) {
	msg := "人机验证未通过或已过期，请重新验证"
	if status == http.StatusServiceUnavailable {
		msg = "人机验证暂时不可用，请稍后重试"
	}
	c.AbortWithStatusJSON(status, gin.H{"status_code": status, "msg": msg})
}

func (g Gate) Challenge(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	host := challengeHost(c)
	site, secret := widgetKeys(host)
	turnstile, image := widgetsConfigured(), PaymentImageEnabled()
	if turnstile && (host == "" || site == "" || secret == "") {
		reject(c, http.StatusServiceUnavailable)
		return
	}
	data := gin.H{"enabled": turnstile || image, "site_key": site, "image_required": image}
	if image && PaymentImageChallenge(c, data) != nil {
		reject(c, http.StatusServiceUnavailable)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status_code": 0, "data": data})
}

func (g Gate) Guard(c *gin.Context) {
	if !Required(c) {
		return
	}
	c.Header("Cache-Control", "no-store")
	if PaymentImageEnabled() && !VerifyPaymentImage(c) {
		reject(c, http.StatusForbidden)
		return
	}
	if !widgetsConfigured() {
		return
	}
	host := challengeHost(c)
	site, secret := widgetKeys(host)
	if host == "" || site == "" || secret == "" {
		reject(c, http.StatusServiceUnavailable)
		return
	}
	token := strings.TrimSpace(c.GetHeader("X-Payment-Turnstile"))
	if token == "" || len(token) > 2048 {
		reject(c, http.StatusForbidden)
		return
	}
	if status := g.verify(c, host, secret, token); status != http.StatusOK {
		reject(c, status)
	}
}

func (g Gate) verify(c *gin.Context, host, secret, token string) int {
	form := url.Values{"secret": {secret}, "response": {token}, "remoteip": {c.ClientIP()}}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, siteverifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return http.StatusServiceUnavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := g.client.Do(req)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return http.StatusServiceUnavailable
	}
	var result struct {
		Success  bool   `json:"success"`
		Hostname string `json:"hostname"`
		Action   string `json:"action"`
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16385))
	if err != nil || len(body) > 16384 || json.Unmarshal(body, &result) != nil {
		return http.StatusServiceUnavailable
	}
	if !result.Success || result.Action != "payment" || !strings.EqualFold(result.Hostname, host) {
		return http.StatusForbidden
	}
	return http.StatusOK
}
