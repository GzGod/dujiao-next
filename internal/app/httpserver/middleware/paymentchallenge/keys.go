package paymentchallenge

import (
	"encoding/json"
	"net"
	"os"
	"strings"
)

func paymentHost(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

func widgetsConfigured() bool {
	return os.Getenv("PAYMENT_TURNSTILE_WIDGETS") != "" || os.Getenv("PAYMENT_TURNSTILE_SITE_KEY") != "" || os.Getenv("PAYMENT_TURNSTILE_SECRET_KEY") != ""
}

// Explicit mappings take precedence. Never send another tenant's key on a miss.
func widgetKeys(host string) (string, string) {
	raw := os.Getenv("PAYMENT_TURNSTILE_WIDGETS")
	if raw == "" {
		return strings.TrimSpace(os.Getenv("PAYMENT_TURNSTILE_SITE_KEY")), strings.TrimSpace(os.Getenv("PAYMENT_TURNSTILE_SECRET_KEY"))
	}
	var groups []struct {
		Hosts     []string
		SiteKey   string `json:"site_key"`
		SecretKey string `json:"secret_key"`
	}
	if json.Unmarshal([]byte(raw), &groups) != nil {
		return "", ""
	}
	for _, group := range groups {
		for _, h := range group.Hosts {
			if h != "" && paymentHost(h) == paymentHost(host) {
				return strings.TrimSpace(group.SiteKey), strings.TrimSpace(group.SecretKey)
			}
		}
	}
	return "", ""
}
