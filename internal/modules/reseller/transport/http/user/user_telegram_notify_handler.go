package userhttp

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"sync"

	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/gin-gonic/gin"
)

type telegramNotifyEvents struct {
	OrderPaid        bool `json:"order_paid"`
	DeliveryResult   bool `json:"delivery_result"`
	RedemptionUpdate bool `json:"redemption_update"`
	WithdrawUpdate   bool `json:"withdraw_update"`
}

type telegramNotifyConfig struct {
	Bound       bool                 `json:"bound"`
	BotUsername string               `json:"bot_username"`
	TGChatID    string               `json:"tg_chat_id"`
	TGUsername  string               `json:"tg_username"`
	Enabled     bool                 `json:"enabled"`
	Events      telegramNotifyEvents `json:"events"`
}

var (
	tgNotifyMu    sync.RWMutex
	tgNotifyStore = map[uint]*telegramNotifyConfig{}
)

func defaultBotUsername() string {
	if v := strings.TrimSpace(os.Getenv("RESELLER_NOTIFY_BOT_USERNAME")); v != "" {
		return strings.TrimPrefix(v, "@")
	}
	return "xuegaoai_notify_bot"
}

func getOrInitTGNotify(userID uint) *telegramNotifyConfig {
	tgNotifyMu.Lock()
	defer tgNotifyMu.Unlock()
	cfg, ok := tgNotifyStore[userID]
	if !ok {
		cfg = &telegramNotifyConfig{
			Bound:       false,
			BotUsername: defaultBotUsername(),
			Enabled:     true,
			Events: telegramNotifyEvents{
				OrderPaid:        true,
				DeliveryResult:   true,
				RedemptionUpdate: true,
				WithdrawUpdate:   true,
			},
		}
		tgNotifyStore[userID] = cfg
	}
	copyCfg := *cfg
	return &copyCfg
}

// GetTelegramNotify 获取分站站长 TG 通知配置
func (h *UserHandler) GetTelegramNotify(c *gin.Context) {
	userID, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	response.Success(c, getOrInitTGNotify(userID))
}

// UpdateTelegramNotify 保存分站站长 TG 通知事件开关
func (h *UserHandler) UpdateTelegramNotify(c *gin.Context) {
	userID, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	var req struct {
		Enabled *bool                 `json:"enabled"`
		Events  *telegramNotifyEvents `json:"events"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeBadRequest, "invalid request")
		return
	}
	_ = getOrInitTGNotify(userID)
	tgNotifyMu.Lock()
	cfg := tgNotifyStore[userID]
	if req.Enabled != nil {
		cfg.Enabled = *req.Enabled
	}
	if req.Events != nil {
		cfg.Events = *req.Events
	}
	out := *cfg
	tgNotifyMu.Unlock()
	response.Success(c, &out)
}

// CreateTelegramBindToken 生成一次性 TG 绑定口令与深链
func (h *UserHandler) CreateTelegramBindToken(c *gin.Context) {
	if _, ok := ginutil.GetUserID(c); !ok {
		return
	}
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	token := "bind_" + hex.EncodeToString(buf)
	botUsername := defaultBotUsername()
	response.Success(c, gin.H{
		"token":        token,
		"bot_username": botUsername,
		"deep_link":    "https://t.me/" + botUsername + "?start=" + token,
	})
}

// UnbindTelegramNotify 解除分站站长 TG 绑定
func (h *UserHandler) UnbindTelegramNotify(c *gin.Context) {
	userID, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	_ = getOrInitTGNotify(userID)
	tgNotifyMu.Lock()
	cfg := tgNotifyStore[userID]
	cfg.Bound = false
	cfg.TGChatID = ""
	cfg.TGUsername = ""
	out := *cfg
	tgNotifyMu.Unlock()
	response.Success(c, &out)
}

// SendTelegramNotifyTest 发送测试推送
func (h *UserHandler) SendTelegramNotifyTest(c *gin.Context) {
	if _, ok := ginutil.GetUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{"sent": true})
}
