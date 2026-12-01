package gptupgrade

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/app/container"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	paymentapp "github.com/dujiao-next/internal/modules/payment/application"
	"github.com/dujiao-next/internal/platform/database/gormdb"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const (
	gptgetBasePath = "/api/v1/open/redemptions"
	redeemAPIRoot  = "https://www.codexgo.shop/redeem-api/codes"
	markupRate     = 1.05
	checkTimeout   = 330 * time.Second
	defaultTimeout = 30 * time.Second
)

// UpgradeQuote caches upstream upgrade quotes server-side so quote.token and supply_price never leak to the browser.
type UpgradeQuote struct {
	ID                uint      `gorm:"primaryKey"`
	AgentQuoteID      string    `gorm:"size:64;uniqueIndex;not null"`
	UserID            uint      `gorm:"index;not null"`
	Email             string    `gorm:"size:128"`
	CurrentPlan       string    `gorm:"size:64"`
	CurrentLabel      string    `gorm:"size:64"`
	Target            string    `gorm:"size:64;not null"`
	TargetLabel       string    `gorm:"size:64"`
	UpstreamProductID uint      `gorm:"not null"`
	UpstreamSKUID     uint      `gorm:"not null"`
	SupplyPrice       string    `gorm:"size:32;not null"`
	RetailPrice       string    `gorm:"size:32;not null"`
	Currency          string    `gorm:"size:16;not null;default:'CNY'"`
	QuoteToken        string    `gorm:"size:128;not null"`
	SessionPayload    string    `gorm:"type:text"`
	ExpiresAt         time.Time `gorm:"index;not null"`
	ConsumedAt        *time.Time
	CreatedAt         time.Time
}

func (UpgradeQuote) TableName() string { return "gpt_upgrade_quotes" }

// UpgradeOrder tracks an upgrade order placed via Alipay / USDT / Wallet against GPTGET.
type UpgradeOrder struct {
	ID                   uint   `gorm:"primaryKey"`
	LocalOrderID         uint   `gorm:"index"`
	LocalOrderNo         string `gorm:"size:64;uniqueIndex;not null"`
	AccessToken          string `gorm:"size:64;index"`
	PaymentID            uint   `gorm:"index"`
	UserID               uint   `gorm:"index;not null"`
	AgentQuoteID         string `gorm:"size:64;index;not null"`
	Email                string `gorm:"size:128"`
	CurrentLabel         string `gorm:"size:64"`
	Target               string `gorm:"size:64;not null"`
	TargetLabel          string `gorm:"size:64"`
	SupplyPrice          string `gorm:"size:32;not null"`
	RetailPrice          string `gorm:"size:32;not null"`
	Currency             string `gorm:"size:16;not null;default:'CNY'"`
	UpstreamOrderNo      string `gorm:"size:64;index"`
	UpstreamCode         string `gorm:"size:128"`
	UpstreamCodeRevision int    `gorm:"not null;default:1"`
	RedemptionReceipt    string `gorm:"size:255"`
	ProgressStatus       string `gorm:"size:32;not null;default:'pending_pay'"`
	FinancialStatus      string `gorm:"size:32"`
	ReleaseStatus        string `gorm:"size:32"`
	ReleaseMode          string `gorm:"size:32"`
	ReleaseReason        string `gorm:"size:64"`
	FailureReason        string `gorm:"size:64"`
	PauseStatus          string `gorm:"size:32"`
	PauseRecoveryStatus  string `gorm:"size:32"`
	CanRefund            bool   `gorm:"not null;default:false"`
	UpstreamRefunded     bool   `gorm:"not null;default:false"`
	LastError            string `gorm:"type:text"`
	LastPolledAt         *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (UpgradeOrder) TableName() string { return "gpt_upgrade_orders" }

type gptgetConn struct {
	BaseURL   string `gorm:"column:base_url"`
	ApiKey    string `gorm:"column:api_key"`
	ApiSecret string `gorm:"column:api_secret"`
}

func loadGptgetConn(app *container.Container) (*gptgetConn, error) {
	var conn gptgetConn
	err := gormdb.DB.Table("site_connections").
		Select("base_url, api_key, api_secret").
		Where("protocol = ? AND status = ?", "gptget", "active").
		Order("id ASC").
		First(&conn).Error
	if err != nil {
		return nil, errors.New("上游 GPTGET 连接未配置")
	}
	if app != nil && app.SiteConnectionService != nil {
		if plain, derr := app.SiteConnectionService.DecryptSecret(conn.ApiSecret); derr == nil && plain != "" {
			conn.ApiSecret = plain
		}
	}
	conn.BaseURL = strings.TrimRight(strings.TrimSpace(conn.BaseURL), "/")
	return &conn, nil
}

func signGptget(method, path, ts string, body []byte, secret string) string {
	md5Sum := md5.Sum(body)
	bodyMD5 := hex.EncodeToString(md5Sum[:])
	msg := strings.Join([]string{method, path, ts, bodyMD5}, "\n")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

type gptgetAPIError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter string
}

func (e *gptgetAPIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("upstream error (%d %s)", e.Status, e.Code)
}

func callGptget(ctx context.Context, conn *gptgetConn, method, resource string, payload any, timeout time.Duration) (json.RawMessage, error) {
	fullPath := gptgetBasePath + resource
	rawURL := conn.BaseURL + fullPath
	var bodyBytes []byte
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		bodyBytes = b
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := signGptget(method, fullPath, ts, bodyBytes, conn.ApiSecret)

	var bodyReader io.Reader
	if method == http.MethodPost {
		bodyReader = bytes.NewReader(bodyBytes)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Dujiao-Next-Api-Key", conn.ApiKey)
	req.Header.Set("Dujiao-Next-Timestamp", ts)
	req.Header.Set("Dujiao-Next-Signature", sig)

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	var envelope struct {
		OK           bool            `json:"ok"`
		ErrorCode    string          `json:"error_code"`
		ErrorMessage string          `json:"error_message"`
		Msg          string          `json:"msg"`
		Data         json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(respBody, &envelope)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !envelope.OK {
		msg := envelope.ErrorMessage
		if msg == "" {
			msg = envelope.Msg
		}
		return nil, &gptgetAPIError{
			Status:     resp.StatusCode,
			Code:       envelope.ErrorCode,
			Message:    msg,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}
	return envelope.Data, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func applyMarkup(supplyStr string) (string, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(supplyStr), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return "", errors.New("无效供货价")
	}
	retail := math.Ceil(v * markupRate)
	return fmt.Sprintf("%.2f", retail), nil
}

func failureHint(reason string) string {
	switch reason {
	case "session_expired":
		return "您的 GPT Session 已失效，请在同一账号下重新获取 Session 并补交以继续办理。"
	case "app_store_unsupported":
		return "当前账号为 Apple App Store / Google Play 移动端订阅，暂不支持网页端升级，请联系客服处理退款。"
	case "quote_exceeded":
		return "官方实时差价已波动或报价已过期，本次未扣款，请联系客服处理退款后重新查价。"
	case "account_risk_restricted":
		return "当前 GPT 账号触发官方风控限制，无法升级，请联系客服处理退款。"
	case "payment_declined_unpaid":
		return "支付渠道受限且未扣款，请联系客服处理退款。"
	case "agent_paused":
		return "订单已在付款前成功暂停并回收，请联系客服处理站内退款。"
	case "eligibility_rejected":
		return "当前账号不符合升级条件（可能已是同档位、存在欠费账单或 Workspace 限制），请联系客服处理退款。"
	default:
		return ""
	}
}

func sanitizeOrder(o *UpgradeOrder) gin.H {
	return gin.H{
		"order_no":              o.LocalOrderNo,
		"email":                 o.Email,
		"current_label":         o.CurrentLabel,
		"target":                o.Target,
		"target_label":          o.TargetLabel,
		"retail_price":          o.RetailPrice,
		"currency":              o.Currency,
		"progress_status":       o.ProgressStatus,
		"release_status":        o.ReleaseStatus,
		"release_mode":          o.ReleaseMode,
		"failure_reason":        o.FailureReason,
		"failure_hint":          failureHint(o.FailureReason),
		"last_error":            o.LastError,
		"pause_status":          o.PauseStatus,
		"pause_recovery_status": o.PauseRecoveryStatus,
		"can_pause":             o.ProgressStatus == "processing" && o.PauseStatus == "" && o.ReleaseStatus != "consumed",
		"can_supplement":        o.FailureReason == "session_expired" && o.ReleaseStatus == "released" && !o.UpstreamRefunded,
		"upstream_refunded":     o.UpstreamRefunded,
		"created_at":            o.CreatedAt,
		"updated_at":            o.UpdatedAt,
	}
}

type publicChannelRow struct {
	ID              uint   `gorm:"column:id" json:"id"`
	Name            string `gorm:"column:name" json:"name"`
	ProviderType    string `gorm:"column:provider_type" json:"provider_type"`
	ChannelType     string `gorm:"column:channel_type" json:"channel_type"`
	InteractionMode string `gorm:"column:interaction_mode" json:"interaction_mode"`
}

func loadActivePaymentChannels() []publicChannelRow {
	var rows []publicChannelRow
	_ = gormdb.DB.Table("payment_channels").
		Select("id, name, provider_type, channel_type, interaction_mode").
		Where("is_active = ? AND deleted_at IS NULL", true).
		Order("sort_order DESC, id ASC").
		Find(&rows).Error
	return rows
}

func submitOrderToGptget(ctx context.Context, app *container.Container, host, scheme string, order *UpgradeOrder) error {
	if order.UpstreamOrderNo != "" {
		return nil
	}
	var quote UpgradeQuote
	if err := gormdb.DB.Where("agent_quote_id = ?", order.AgentQuoteID).First(&quote).Error; err != nil {
		return errors.New("关联报价不存在")
	}
	conn, err := loadGptgetConn(app)
	if err != nil {
		return err
	}
	callbackURL := fmt.Sprintf("%s://%s/api/v1/hooks/gptget-upgrade", scheme, host)
	rawOrder, err := callGptget(ctx, conn, http.MethodPost, "/orders", map[string]any{
		"request_id":                  "upg-buy-" + order.LocalOrderNo,
		"external_order_no":           order.LocalOrderNo,
		"sku_id":                      quote.UpstreamSKUID,
		"expected_unit_price":         quote.SupplyPrice,
		"currency":                    "CNY",
		"upgrade_quote":               quote.QuoteToken,
		"upgrade_session":             quote.SessionPayload,
		"upgrade_consent":             true,
		"issue_redemption_receipt":    true,
		"callback_url":                callbackURL,
		"notify_redemption_completed": true,
	}, defaultTimeout)
	if err != nil {
		order.ProgressStatus = "failed"
		order.LastError = err.Error()
		order.UpdatedAt = time.Now()
		_ = gormdb.DB.Save(order).Error
		return err
	}
	var upResp struct {
		OrderNo           string `json:"order_no"`
		Code              string `json:"code"`
		CodeRevision      int    `json:"code_revision"`
		ProgressStatus    string `json:"progress_status"`
		RedemptionReceipt string `json:"redemption_receipt"`
	}
	_ = json.Unmarshal(rawOrder, &upResp)
	if upResp.CodeRevision <= 0 {
		upResp.CodeRevision = 1
	}
	if upResp.ProgressStatus == "" {
		upResp.ProgressStatus = "processing"
	}
	now := time.Now()
	_ = gormdb.DB.Model(&quote).Updates(map[string]any{
		"consumed_at":     now,
		"session_payload": "",
	}).Error
	order.UpstreamOrderNo = upResp.OrderNo
	order.UpstreamCode = upResp.Code
	order.UpstreamCodeRevision = upResp.CodeRevision
	order.RedemptionReceipt = upResp.RedemptionReceipt
	order.ProgressStatus = upResp.ProgressStatus
	order.LastError = ""
	order.UpdatedAt = now
	_ = gormdb.DB.Save(order).Error
	return nil
}

// RegisterPublicRoutes registers public (no-login-required) upgrade endpoints + completion webhook.
func RegisterPublicRoutes(public *gin.RouterGroup, app *container.Container) {
	public.POST("/hooks/gptget-upgrade", func(c *gin.Context) {
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1*1024*1024))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false})
			return
		}
		conn, err := loadGptgetConn(app)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false})
			return
		}
		ts := c.GetHeader("Dujiao-Next-Timestamp")
		sig := c.GetHeader("Dujiao-Next-Signature")
		if ts != "" && sig != "" {
			expected := signGptget(http.MethodPost, c.Request.URL.Path, ts, body, conn.ApiSecret)
			if !hmac.Equal([]byte(strings.ToLower(sig)), []byte(strings.ToLower(expected))) {
				c.JSON(http.StatusUnauthorized, gin.H{"ok": false})
				return
			}
		}
		var evt struct {
			Event           string `json:"event"`
			OrderNo         string `json:"order_no"`
			ExternalOrderNo string `json:"external_order_no"`
			Status          string `json:"status"`
		}
		if err := json.Unmarshal(body, &evt); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false})
			return
		}
		if evt.Event == "redemption.completed" || evt.Status == "completed" {
			_ = gormdb.DB.Model(&UpgradeOrder{}).
				Where("local_order_no = ? OR upstream_order_no = ?", evt.ExternalOrderNo, evt.OrderNo).
				Updates(map[string]any{
					"progress_status": "completed",
					"release_status":  "consumed",
					"updated_at":      time.Now(),
				}).Error
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// Public check: NO login required!
	public.POST("/public/gpt-upgrade/check", func(c *gin.Context) {
		var req struct {
			Session string `json:"session"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Session) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请粘贴完整的 GPT Session JSON"})
			return
		}
		conn, err := loadGptgetConn(app)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), checkTimeout)
		defer cancel()
		rawData, err := callGptget(ctx, conn, http.MethodPost, "/upgrades/check", map[string]any{
			"session":        strings.TrimSpace(req.Session),
			"include_quotes": true,
		}, checkTimeout)
		if err != nil {
			var apiErr *gptgetAPIError
			if errors.As(err, &apiErr) {
				status := apiErr.Status
				if status < 400 || status >= 600 || status == http.StatusUnauthorized || status == http.StatusForbidden {
					status = http.StatusBadGateway
				}
				c.JSON(status, gin.H{"status_code": status, "msg": apiErr.Error(), "error_code": apiErr.Code, "retry_after": apiErr.RetryAfter})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "查价超时或上游暂不可用，请稍后重试"})
			return
		}

		var checked struct {
			Email                string `json:"email"`
			CurrentPlan          string `json:"current_plan"`
			CurrentLabel         string `json:"current_label"`
			EntitlementExpiresAt string `json:"entitlement_expires_at"`
			Message              string `json:"message"`
			Quotes               []struct {
				Token       string `json:"token"`
				Target      string `json:"target"`
				TargetLabel string `json:"target_label"`
				ProductID   uint   `json:"product_id"`
				SKUID       uint   `json:"sku_id"`
				Price       string `json:"price"`
				Currency    string `json:"currency"`
				ExpiresAt   string `json:"expires_at"`
			} `json:"quotes"`
			QuoteErrors []struct {
				Target  string `json:"target"`
				Message string `json:"message"`
			} `json:"quote_errors"`
		}
		if err := json.Unmarshal(rawData, &checked); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "上游查价响应解析失败"})
			return
		}

		options := make([]gin.H, 0, len(checked.Quotes))
		for _, q := range checked.Quotes {
			retailPrice, err := applyMarkup(q.Price)
			if err != nil {
				continue
			}
			expAt, err := time.Parse(time.RFC3339, q.ExpiresAt)
			if err != nil {
				expAt = time.Now().Add(9 * time.Minute)
			}
			agentQuoteID := "aq_" + randomHex(12)
			rec := UpgradeQuote{
				AgentQuoteID:      agentQuoteID,
				UserID:            c.GetUint("user_id"),
				Email:             checked.Email,
				CurrentPlan:       checked.CurrentPlan,
				CurrentLabel:      checked.CurrentLabel,
				Target:            q.Target,
				TargetLabel:       q.TargetLabel,
				UpstreamProductID: q.ProductID,
				UpstreamSKUID:     q.SKUID,
				SupplyPrice:       q.Price,
				RetailPrice:       retailPrice,
				Currency:          "CNY",
				QuoteToken:        q.Token,
				SessionPayload:    strings.TrimSpace(req.Session),
				ExpiresAt:         expAt,
				CreatedAt:         time.Now(),
			}
			if err := gormdb.DB.Create(&rec).Error; err != nil {
				continue
			}
			options = append(options, gin.H{
				"agent_quote_id": agentQuoteID,
				"target":         q.Target,
				"target_label":   q.TargetLabel,
				"retail_price":   retailPrice,
				"currency":       "CNY",
				"expires_at":     expAt.Format(time.RFC3339),
			})
		}

		response.Success(c, gin.H{
			"email":                  checked.Email,
			"current_plan":           checked.CurrentPlan,
			"current_label":          checked.CurrentLabel,
			"entitlement_expires_at": checked.EntitlementExpiresAt,
			"options":                options,
			"unavailable":            checked.QuoteErrors,
			"message":                checked.Message,
			"payment_channels":       loadActivePaymentChannels(),
		})
	})

	// Public pay: supports Alipay, USDT, and (if logged in) wallet balance!
	public.POST("/public/gpt-upgrade/pay", func(c *gin.Context) {
		var req struct {
			AgentQuoteID string `json:"agent_quote_id"`
			Confirmed    bool   `json:"confirmed"`
			ChannelID    uint   `json:"channel_id"`
			UseBalance   bool   `json:"use_balance"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.AgentQuoteID) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "缺少报价 ID"})
			return
		}
		if !req.Confirmed {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请先核对当前套餐、目标档位与价格并勾选确认"})
			return
		}
		if req.ChannelID == 0 && !req.UseBalance {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请选择支付方式（支付宝 / USDT）"})
			return
		}

		var quote UpgradeQuote
		if err := gormdb.DB.Where("agent_quote_id = ?", strings.TrimSpace(req.AgentQuoteID)).First(&quote).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status_code": 404, "msg": "报价不存在或已失效，请重新查价"})
			return
		}
		if quote.ConsumedAt != nil {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "该报价已下单，请勿重复提交"})
			return
		}
		if time.Until(quote.ExpiresAt) <= 10*time.Second {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "报价已过期，请重新查价确认"})
			return
		}

		retailDec, err := decimal.NewFromString(quote.RetailPrice)
		if err != nil || !retailDec.IsPositive() {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "无效订单金额"})
			return
		}

		localOrderNo := "UPG" + time.Now().Format("20060102150405") + strings.ToUpper(randomHex(3))
		accessToken := randomHex(16)
		exp := quote.ExpiresAt
		now := time.Now()
		localOrder := orderdomain.Order{
			OrderNo:        localOrderNo,
			UserID:         c.GetUint("user_id"),
			GuestEmail:     quote.Email,
			Status:         "pending_payment",
			Currency:       "CNY",
			OriginalAmount: money.FromDecimal(retailDec),
			TotalAmount:    money.FromDecimal(retailDec),
			ExpiresAt:      &exp,
			ClientIP:       c.ClientIP(),
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := gormdb.DB.Create(&localOrder).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status_code": 500, "msg": "创建订单失败"})
			return
		}

		payRes, err := app.PaymentService.CreatePayment(paymentapp.CreatePaymentInput{
			OrderID:    localOrder.ID,
			ChannelID:  req.ChannelID,
			UseBalance: req.UseBalance && localOrder.UserID > 0,
			ClientIP:   c.ClientIP(),
			Context:    c.Request.Context(),
		})
		if err != nil {
			_ = gormdb.DB.Model(&localOrder).Update("status", "canceled").Error
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "发起支付失败：" + err.Error()})
			return
		}

		var payID uint
		if payRes.Payment != nil {
			payID = payRes.Payment.ID
		}
		upgOrder := UpgradeOrder{
			LocalOrderID:   localOrder.ID,
			LocalOrderNo:   localOrderNo,
			AccessToken:    accessToken,
			PaymentID:      payID,
			UserID:         localOrder.UserID,
			AgentQuoteID:   quote.AgentQuoteID,
			Email:          quote.Email,
			CurrentLabel:   quote.CurrentLabel,
			Target:         quote.Target,
			TargetLabel:    quote.TargetLabel,
			SupplyPrice:    quote.SupplyPrice,
			RetailPrice:    quote.RetailPrice,
			Currency:       "CNY",
			ProgressStatus: "pending_pay",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		_ = gormdb.DB.Create(&upgOrder).Error

		scheme := "https"
		if c.Request.TLS == nil && !strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
			scheme = "http"
		}

		if payRes.OrderPaid {
			ctx, cancel := context.WithTimeout(c.Request.Context(), defaultTimeout)
			_ = submitOrderToGptget(ctx, app, c.Request.Host, scheme, &upgOrder)
			cancel()
			response.Success(c, gin.H{
				"paid":         true,
				"access_token": accessToken,
				"order":        sanitizeOrder(&upgOrder),
			})
			return
		}

		payInfo := gin.H{
			"payment_id": payID,
			"amount":     quote.RetailPrice,
			"currency":   "CNY",
			"expires_at": exp.Format(time.RFC3339),
		}
		if payRes.Payment != nil {
			payInfo["qr_code"] = payRes.Payment.QRCode
			payInfo["pay_url"] = payRes.Payment.PayURL
			payInfo["interaction_mode"] = payRes.Payment.InteractionMode
			payInfo["channel_type"] = payRes.Payment.ChannelType
		}
		response.Success(c, gin.H{
			"paid":         false,
			"access_token": accessToken,
			"payment":      payInfo,
			"order":        sanitizeOrder(&upgOrder),
		})
	})

	// Public poll: checks payment status -> auto submits to GPTGET -> polls GPTGET -> auto-refunds agent upstream wallet
	public.GET("/public/gpt-upgrade/orders/:order_no", func(c *gin.Context) {
		token := strings.TrimSpace(c.Query("token"))
		var order UpgradeOrder
		if err := gormdb.DB.Where("local_order_no = ? AND access_token = ?", strings.TrimSpace(c.Param("order_no")), token).First(&order).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status_code": 404, "msg": "升级订单不存在"})
			return
		}

		if order.ProgressStatus == "pending_pay" && order.LocalOrderID > 0 {
			var status string
			_ = gormdb.DB.Table("orders").Select("status").Where("id = ?", order.LocalOrderID).Scan(&status).Error
			if status == "paid" || status == "processing" || status == "delivered" || status == "completed" {
				scheme := "https"
				if c.Request.TLS == nil && !strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
					scheme = "http"
				}
				ctx, cancel := context.WithTimeout(c.Request.Context(), defaultTimeout)
				_ = submitOrderToGptget(ctx, app, c.Request.Host, scheme, &order)
				cancel()
			}
		}

		shouldPoll := order.UpstreamOrderNo != "" &&
			order.ProgressStatus != "completed" &&
			!order.UpstreamRefunded &&
			(order.LastPolledAt == nil || time.Since(*order.LastPolledAt) >= 8*time.Second)

		if shouldPoll {
			if conn, err := loadGptgetConn(app); err == nil {
				ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
				raw, err := callGptget(ctx, conn, http.MethodGet, "/orders/"+url.PathEscape(order.UpstreamOrderNo), nil, 15*time.Second)
				cancel()
				if err == nil {
					var up struct {
						ProgressStatus  string `json:"progress_status"`
						FinancialStatus string `json:"financial_status"`
						ReleaseStatus   string `json:"release_status"`
						ReleaseMode     string `json:"release_mode"`
						ReleaseReason   string `json:"release_reason"`
						FailureReason   string `json:"failure_reason"`
						CanRefund       bool   `json:"can_refund"`
						CodeRevision    int    `json:"code_revision"`
						Pause           *struct {
							Status         string `json:"status"`
							RecoveryStatus string `json:"recovery_status"`
						} `json:"pause"`
					}
					if json.Unmarshal(raw, &up) == nil {
						now := time.Now()
						order.LastPolledAt = &now
						if up.ProgressStatus != "" {
							order.ProgressStatus = up.ProgressStatus
						}
						order.FinancialStatus = up.FinancialStatus
						order.ReleaseStatus = up.ReleaseStatus
						order.ReleaseMode = up.ReleaseMode
						order.ReleaseReason = up.ReleaseReason
						order.FailureReason = up.FailureReason
						order.CanRefund = up.CanRefund
						if up.CodeRevision > 0 {
							order.UpstreamCodeRevision = up.CodeRevision
						}
						if up.Pause != nil {
							order.PauseStatus = up.Pause.Status
							order.PauseRecoveryStatus = up.Pause.RecoveryStatus
						}
						if up.FinancialStatus == "refunded" {
							order.UpstreamRefunded = true
						}
						if order.ReleaseStatus == "released" && order.ReleaseMode == "refund_only" && order.CanRefund && !order.UpstreamRefunded && order.FailureReason != "session_expired" {
							rctx, rcancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
							_, rerr := callGptget(rctx, conn, http.MethodPost, "/orders/"+url.PathEscape(order.UpstreamOrderNo)+"/refund", map[string]any{
								"request_id":             fmt.Sprintf("upg-refund-%s-r%d", order.UpstreamOrderNo, order.UpstreamCodeRevision),
								"expected_code_revision": order.UpstreamCodeRevision,
								"reason":                 fmt.Sprintf("升级单未扣款自动退款(%s)", order.FailureReason),
							}, 15*time.Second)
							rcancel()
							if rerr == nil {
								order.UpstreamRefunded = true
								order.FinancialStatus = "refunded"
							}
						}
						order.UpdatedAt = now
						_ = gormdb.DB.Save(&order).Error
					}
				}
			}
		}

		response.Success(c, sanitizeOrder(&order))
	})

	public.POST("/public/gpt-upgrade/orders/:order_no/pause", func(c *gin.Context) {
		token := strings.TrimSpace(c.Query("token"))
		var order UpgradeOrder
		if err := gormdb.DB.Where("local_order_no = ? AND access_token = ?", strings.TrimSpace(c.Param("order_no")), token).First(&order).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status_code": 404, "msg": "升级订单不存在"})
			return
		}
		if order.UpstreamOrderNo == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "订单尚未提交上游"})
			return
		}
		conn, err := loadGptgetConn(app)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		_, err = callGptget(ctx, conn, http.MethodPost, "/orders/"+url.PathEscape(order.UpstreamOrderNo)+"/pause", map[string]any{
			"request_id": "upg-pause-" + order.LocalOrderNo,
		}, 15*time.Second)
		if err != nil {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "暂停失败：" + err.Error()})
			return
		}
		order.PauseStatus = "paused"
		order.LastPolledAt = nil
		order.UpdatedAt = time.Now()
		_ = gormdb.DB.Save(&order).Error
		response.Success(c, sanitizeOrder(&order))
	})

	public.POST("/public/gpt-upgrade/orders/:order_no/supplement", func(c *gin.Context) {
		token := strings.TrimSpace(c.Query("token"))
		var req struct {
			Session     string `json:"session"`
			Email       string `json:"email"`
			CrossDevice bool   `json:"cross_device"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Session) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请粘贴同一 GPT 账号的新 Session JSON"})
			return
		}
		var order UpgradeOrder
		if err := gormdb.DB.Where("local_order_no = ? AND access_token = ?", strings.TrimSpace(c.Param("order_no")), token).First(&order).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status_code": 404, "msg": "升级订单不存在"})
			return
		}
		if order.UpstreamCode == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "缺少上游核销码，无法补交"})
			return
		}
		client := &http.Client{Timeout: 20 * time.Second}
		vBody, _ := json.Marshal(map[string]any{"code": order.UpstreamCode})
		vResp, err := client.Post(redeemAPIRoot+"/verify", "application/json", bytes.NewReader(vBody))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "校验补交状态失败"})
			return
		}
		defer vResp.Body.Close()
		var verified struct {
			StatusCode int    `json:"status_code"`
			Msg        string `json:"msg"`
			Data       struct {
				CanSubmit bool `json:"can_submit"`
				Version   int  `json:"version"`
			} `json:"data"`
		}
		_ = json.NewDecoder(vResp.Body).Decode(&verified)
		if verified.StatusCode != 0 || !verified.Data.CanSubmit {
			msg := verified.Msg
			if msg == "" {
				msg = "当前订单状态不可补交资料"
			}
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": msg})
			return
		}
		payload := map[string]any{
			"code":    order.UpstreamCode,
			"version": verified.Data.Version,
			"session": strings.TrimSpace(req.Session),
			"email":   strings.TrimSpace(req.Email),
			"consent": true,
		}
		if req.CrossDevice || order.RedemptionReceipt == "" {
			payload["cross_device"] = true
		}
		sBody, _ := json.Marshal(payload)
		sReq, _ := http.NewRequest(http.MethodPost, redeemAPIRoot+"/submit-with-receipt", bytes.NewReader(sBody))
		sReq.Header.Set("Content-Type", "application/json")
		if !req.CrossDevice && order.RedemptionReceipt != "" {
			sReq.Header.Set("X-Redemption-Receipt", order.RedemptionReceipt)
		}
		sResp, err := client.Do(sReq)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "补交 Session 失败，请重试"})
			return
		}
		defer sResp.Body.Close()
		var submitted struct {
			StatusCode int    `json:"status_code"`
			Msg        string `json:"msg"`
			Data       struct {
				Submitted bool   `json:"submitted"`
				Receipt   string `json:"receipt"`
			} `json:"data"`
		}
		_ = json.NewDecoder(sResp.Body).Decode(&submitted)
		if submitted.StatusCode != 0 || !submitted.Data.Submitted {
			msg := submitted.Msg
			if msg == "" {
				msg = "补交失败，请确认提交的是同一原 GPT 账号的 Session"
			}
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": msg})
			return
		}
		if submitted.Data.Receipt != "" {
			order.RedemptionReceipt = submitted.Data.Receipt
		}
		order.ProgressStatus = "processing"
		order.FailureReason = ""
		order.LastPolledAt = nil
		order.UpdatedAt = time.Now()
		_ = gormdb.DB.Save(&order).Error
		response.Success(c, sanitizeOrder(&order))
	})
}

// RegisterUserRoutes is kept for backward compatibility (all routes now live under public).
func RegisterUserRoutes(_ *gin.RouterGroup, _ *container.Container) {}

// RegisterAdminRoutes registers read-only GPTGET reconciliation ledger proxy routes for Admin.
func RegisterAdminRoutes(admin *gin.RouterGroup, app *container.Container) {
	proxyGet := func(c *gin.Context, resource string) {
		conn, err := loadGptgetConn(app)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
		defer cancel()
		raw, err := callGptget(ctx, conn, http.MethodGet, resource, nil, 20*time.Second)
		if err != nil {
			var apiErr *gptgetAPIError
			if errors.As(err, &apiErr) {
				status := apiErr.Status
				if status < 400 || status >= 600 || status == http.StatusUnauthorized {
					status = http.StatusBadGateway
				}
				c.JSON(status, gin.H{"status_code": status, "msg": apiErr.Error(), "error_code": apiErr.Code})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "查询上游对账账本失败：" + err.Error()})
			return
		}
		var data any
		if err := json.Unmarshal(raw, &data); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "解析上游对账数据失败"})
			return
		}
		response.Success(c, data)
	}

	admin.GET("/upstream-reconciliation/periods", func(c *gin.Context) {
		proxyGet(c, "/account/reconciliation/periods")
	})

	admin.GET("/upstream-reconciliation/periods/:period_no", func(c *gin.Context) {
		periodNo := strings.TrimSpace(c.Param("period_no"))
		if periodNo == "" {
			periodNo = "current"
		}
		proxyGet(c, "/account/reconciliation/periods/"+url.PathEscape(periodNo))
	})

	admin.GET("/upstream-reconciliation/orders/:reference", func(c *gin.Context) {
		ref := strings.TrimSpace(c.Param("reference"))
		if ref == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请输入要反查的单号"})
			return
		}
		proxyGet(c, "/account/reconciliation/orders/"+url.PathEscape(ref))
	})
}
