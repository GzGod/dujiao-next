package herosms

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/dujiao-next/internal/app/container"
	"github.com/dujiao-next/internal/constants"
	orderrefund "github.com/dujiao-next/internal/modules/order/application/refund"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/platform/database/gormdb"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/gin-gonic/gin"
)

const (
	heroSMSBaseURL        = "https://hero-sms.com/stubs/handler_api.php"
	heroSMSServiceOpenAI  = "dr"
	heroSMSCountryUSAPhys = "187"
	heroSMSProductSlug    = "openai-us-sms"
	maxSMSAttempts        = 3
	cancelCooldownSeconds = 90
	activationTTL         = 20 * time.Minute
)

// Activation persists a Hero-SMS number activation bound to a paid order.
type Activation struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OrderID      uint      `gorm:"index;not null" json:"order_id"`
	OrderNo      string    `gorm:"size:64;index;not null" json:"order_no"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	ActivationID string    `gorm:"size:64;index;not null" json:"activation_id"`
	PhoneNumber  string    `gorm:"size:32;not null" json:"phone_number"`
	SMSCode      string    `gorm:"size:32" json:"sms_code"`
	Status       string    `gorm:"size:24;not null;default:'waiting'" json:"status"` // waiting, received, canceled, refunded
	Attempt      int       `gorm:"not null;default:1" json:"attempt"`
	ExpiresAt    time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Activation) TableName() string { return "herosms_activations" }

func apiKey() string {
	return strings.TrimSpace(os.Getenv("HEROSMS_API_KEY"))
}

func callHeroSMS(ctx context.Context, params url.Values) (string, error) {
	key := apiKey()
	if key == "" {
		return "", fmt.Errorf("接码服务未配置 API Key")
	}
	params.Set("api_key", key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, heroSMSBaseURL+"?"+params.Encode(), nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func loadEligibleOrder(app *container.Container, userID uint, orderNo string) (*orderdomain.Order, error) {
	var order orderdomain.Order
	if err := gormdb.DB.Preload("Items").Preload("Children.Items").
		Where("order_no = ? AND user_id = ? AND parent_id IS NULL AND deleted_at IS NULL", orderNo, userID).
		First(&order).Error; err != nil {
		return nil, err
	}
	if order.PaidAt == nil || order.Status == constants.OrderStatusCanceled || order.Status == constants.OrderStatusRefunded {
		return nil, fmt.Errorf("订单未支付或已关闭")
	}
	return &order, nil
}

func buildStateResponse(order *orderdomain.Order, list []Activation) gin.H {
	now := time.Now()
	var latest *Activation
	var received *Activation
	for i := range list {
		if list[i].Status == "received" {
			received = &list[i]
		}
		latest = &list[i]
	}
	if received != nil {
		latest = received
	}
	attemptsUsed := len(list)
	canRequest := received == nil && attemptsUsed == 0
	canReplace := false
	canRefund := false
	cooldownLeft := 0
	if received == nil && latest != nil {
		elapsed := int(now.Sub(latest.CreatedAt).Seconds())
		if latest.Status == "waiting" {
			if elapsed < cancelCooldownSeconds {
				cooldownLeft = cancelCooldownSeconds - elapsed
			} else {
				if attemptsUsed < maxSMSAttempts {
					canReplace = true
				}
				if attemptsUsed >= maxSMSAttempts || now.After(latest.ExpiresAt) {
					canRefund = true
				}
			}
		} else if latest.Status == "canceled" {
			if attemptsUsed < maxSMSAttempts {
				canRequest = true
			} else {
				canRefund = true
			}
		}
	}
	return gin.H{
		"order_no":      order.OrderNo,
		"activation":    latest,
		"attempts_used": attemptsUsed,
		"max_attempts":  maxSMSAttempts,
		"can_request":   canRequest,
		"can_replace":   canReplace,
		"can_refund":    canRefund,
		"cooldown_left": cooldownLeft,
	}
}

// RegisterUserRoutes registers /api/v1/orders/:order_no/sms endpoints on the authenticated user group.
func RegisterUserRoutes(group *gin.RouterGroup, app *container.Container) {
	group.GET("/orders/:order_no/sms", func(c *gin.Context) {
		uid, ok := ginutil.GetUserID(c)
		if !ok {
			return
		}
		order, err := loadEligibleOrder(app, uid, strings.TrimSpace(c.Param("order_no")))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": err.Error()})
			return
		}
		var list []Activation
		_ = gormdb.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&list).Error
		if len(list) > 0 {
			last := &list[len(list)-1]
			if last.Status == "waiting" {
				ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
				raw, callErr := callHeroSMS(ctx, url.Values{"action": {"getStatus"}, "id": {last.ActivationID}})
				cancel()
				if callErr == nil {
					if strings.HasPrefix(raw, "STATUS_OK:") {
						code := strings.TrimSpace(strings.TrimPrefix(raw, "STATUS_OK:"))
						now := time.Now()
						last.SMSCode = code
						last.Status = "received"
						last.UpdatedAt = now
						_ = gormdb.DB.Save(last).Error
						// Mark order delivered/completed
						_ = gormdb.DB.Model(&orderdomain.Order{}).Where("id = ? OR parent_id = ?", order.ID, order.ID).
							Updates(map[string]interface{}{"status": constants.OrderStatusDelivered, "updated_at": now}).Error
					} else if raw == "STATUS_CANCEL" {
						last.Status = "canceled"
						last.UpdatedAt = time.Now()
						_ = gormdb.DB.Save(last).Error
					}
				}
			}
		}
		response.Success(c, buildStateResponse(order, list))
	})

	group.POST("/orders/:order_no/sms/request", func(c *gin.Context) {
		uid, ok := ginutil.GetUserID(c)
		if !ok {
			return
		}
		order, err := loadEligibleOrder(app, uid, strings.TrimSpace(c.Param("order_no")))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": err.Error()})
			return
		}
		var list []Activation
		_ = gormdb.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&list).Error
		for _, item := range list {
			if item.Status == "received" {
				c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "该订单已收到验证码，无法重复取号"})
				return
			}
		}
		if len(list) >= maxSMSAttempts {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "已达最大换号次数，请点击退回钱包余额"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		if len(list) > 0 {
			prev := &list[len(list)-1]
			if prev.Status == "waiting" {
				if time.Since(prev.CreatedAt) < cancelCooldownSeconds*time.Second {
					c.JSON(http.StatusTooManyRequests, gin.H{"status_code": 429, "msg": "取号需满 90 秒后才可免费换号"})
					return
				}
				_, _ = callHeroSMS(ctx, url.Values{"action": {"setStatus"}, "id": {prev.ActivationID}, "status": {"8"}})
				prev.Status = "canceled"
				prev.UpdatedAt = time.Now()
				_ = gormdb.DB.Save(prev).Error
			}
		}
		raw, err := callHeroSMS(ctx, url.Values{
			"action":  {"getNumber"},
			"service": {heroSMSServiceOpenAI},
			"country": {heroSMSCountryUSAPhys},
		})
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "上游接码服务暂不可用，请稍后重试"})
			return
		}
		if !strings.HasPrefix(raw, "ACCESS_NUMBER:") {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "当前暂无可用美国实体号（" + raw + "），请稍后重试"})
			return
		}
		parts := strings.SplitN(raw, ":", 3)
		if len(parts) != 3 {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "上游返回格式异常"})
			return
		}
		now := time.Now()
		act := Activation{
			OrderID:      order.ID,
			OrderNo:      order.OrderNo,
			UserID:       uid,
			ActivationID: strings.TrimSpace(parts[1]),
			PhoneNumber:  strings.TrimSpace(parts[2]),
			Status:       "waiting",
			Attempt:      len(list) + 1,
			ExpiresAt:    now.Add(activationTTL),
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := gormdb.DB.Create(&act).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status_code": 500, "msg": "保存取号记录失败"})
			return
		}
		list = append(list, act)
		response.Success(c, buildStateResponse(order, list))
	})

	group.POST("/orders/:order_no/sms/refund", func(c *gin.Context) {
		uid, ok := ginutil.GetUserID(c)
		if !ok {
			return
		}
		order, err := loadEligibleOrder(app, uid, strings.TrimSpace(c.Param("order_no")))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": err.Error()})
			return
		}
		var list []Activation
		_ = gormdb.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&list).Error
		for _, item := range list {
			if item.Status == "received" {
				c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "该订单已收到验证码，无法退款"})
				return
			}
		}
		if len(list) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请先尝试获取手机号"})
			return
		}
		last := &list[len(list)-1]
		if last.Status == "waiting" && len(list) < maxSMSAttempts && time.Now().Before(last.ExpiresAt) {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "请先尝试免费换号或等待 20 分钟超时"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		if last.Status == "waiting" {
			_, _ = callHeroSMS(ctx, url.Values{"action": {"setStatus"}, "id": {last.ActivationID}, "status": {"8"}})
		}
		cancel()
		remaining := order.TotalAmount.Decimal.Sub(order.RefundedAmount.Decimal).Round(2)
		if remaining.IsPositive() {
			if _, _, _, err := app.OrderRefundService.AdminRefundToWallet(orderrefund.AdminRefundToWalletInput{
				OrderID: order.ID,
				Amount:  money.FromDecimal(remaining),
				Remark:  "OpenAI 接码未收到短信，自动退回钱包余额",
			}); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status_code": 500, "msg": "退回钱包余额失败，请联系客服"})
				return
			}
		}
		_ = gormdb.DB.Model(&Activation{}).Where("order_id = ? AND status = ?", order.ID, "waiting").
			Updates(map[string]interface{}{"status": "refunded", "updated_at": time.Now()}).Error
		response.Success(c, gin.H{"refunded": true})
	})
}
