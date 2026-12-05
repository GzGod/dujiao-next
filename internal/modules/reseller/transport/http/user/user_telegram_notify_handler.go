package userhttp

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dujiao-next/internal/modules/reseller/application"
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
	ResellerID  uint                 `json:"reseller_id,omitempty"`
	Bound       bool                 `json:"bound"`
	BotUsername string               `json:"bot_username"`
	TGChatID    string               `json:"tg_chat_id"`
	TGUsername  string               `json:"tg_username"`
	Enabled     bool                 `json:"enabled"`
	Events      telegramNotifyEvents `json:"events"`
}

type pendingBindToken struct {
	UserID    uint
	ExpiresAt time.Time
}

var (
	tgNotifyMu     sync.RWMutex
	tgNotifyLoaded bool
	tgNotifyStore  = map[uint]*telegramNotifyConfig{}
	tgBindTokens   = map[string]pendingBindToken{}
)

func tgNotifyStorePath() string {
	if p := strings.TrimSpace(os.Getenv("RESELLER_TG_NOTIFY_STORE")); p != "" {
		return p
	}
	return "/var/lib/aishop-live/reseller-tg-notify.json"
}

func loadTGNotifyStoreLocked() {
	if tgNotifyLoaded {
		return
	}
	tgNotifyLoaded = true
	raw, err := os.ReadFile(tgNotifyStorePath())
	if err != nil || len(raw) == 0 {
		return
	}
	_ = json.Unmarshal(raw, &tgNotifyStore)
}

func saveTGNotifyStoreLocked() {
	p := tgNotifyStorePath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if raw, err := json.MarshalIndent(tgNotifyStore, "", "  "); err == nil {
		_ = os.WriteFile(p, raw, 0o600)
	}
}

func defaultBotUsername() string {
	for _, key := range []string{"RESELLER_NOTIFY_BOT_USERNAME", "DELIVERY_TELEGRAM_BOT_USERNAME"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return strings.TrimPrefix(v, "@")
		}
	}
	return "xuegaoaibot"
}

func defaultBotToken() string {
	for _, key := range []string{"RESELLER_NOTIFY_BOT_TOKEN", "DELIVERY_TELEGRAM_BOT_TOKEN"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return ""
}

func getOrInitTGNotify(userID uint) *telegramNotifyConfig {
	tgNotifyMu.Lock()
	defer tgNotifyMu.Unlock()
	loadTGNotifyStoreLocked()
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
	} else {
		cfg.BotUsername = defaultBotUsername()
	}
	copyCfg := *cfg
	return &copyCfg
}

// CompleteTelegramBind 供现有 Telegram Bot Webhook 在收到 /start bind_xxx 时调用完成绑定。
func CompleteTelegramBind(token, chatID, username string) bool {
	token = strings.TrimSpace(token)
	chatID = strings.TrimSpace(chatID)
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if token == "" || chatID == "" {
		return false
	}
	tgNotifyMu.Lock()
	defer tgNotifyMu.Unlock()
	loadTGNotifyStoreLocked()
	entry, ok := tgBindTokens[token]
	if !ok || time.Now().After(entry.ExpiresAt) {
		delete(tgBindTokens, token)
		return false
	}
	delete(tgBindTokens, token)
	cfg, exists := tgNotifyStore[entry.UserID]
	if !exists {
		cfg = &telegramNotifyConfig{
			Enabled: true,
			Events: telegramNotifyEvents{
				OrderPaid:        true,
				DeliveryResult:   true,
				RedemptionUpdate: true,
				WithdrawUpdate:   true,
			},
		}
		tgNotifyStore[entry.UserID] = cfg
	}
	cfg.Bound = true
	cfg.BotUsername = defaultBotUsername()
	cfg.TGChatID = chatID
	cfg.TGUsername = username
	saveTGNotifyStoreLocked()
	return true
}

func SendTelegramText(chatID, text string) error {
	token := defaultBotToken()
	if token == "" {
		return fmt.Errorf("telegram bot token not configured")
	}
	payload, _ := json.Marshal(map[string]string{
		"chat_id": chatID,
		"text":    text,
	})
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post("https://api.telegram.org/bot"+token+"/sendMessage", "application/json", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram api status %d", resp.StatusCode)
	}
	return nil
}

func init() {
	application.OnResellerOrderPaid = func(resellerID uint, orderNo, domain, amount, currency, profit string) {
		NotifyResellerByID(resellerID, "order_paid", fmt.Sprintf(
			"🔔 分站新订单已付款\n\n订单号：%s\n分站域名：%s\n实付金额：%s %s\n预计分润：+%s %s\n时间：%s",
			orderNo, domain, amount, currency, profit, currency, time.Now().Format("2006-01-02 15:04:05"),
		))
	}
}

// NotifyResellerByID 仅向指定分站站长本人绑定的 tg_chat_id 异步发送通知。
func NotifyResellerByID(resellerID uint, eventKey, text string) {
	if resellerID == 0 || strings.TrimSpace(text) == "" {
		return
	}
	tgNotifyMu.Lock()
	loadTGNotifyStoreLocked()
	var chatID string
	for _, cfg := range tgNotifyStore {
		if cfg == nil || cfg.ResellerID != resellerID || !cfg.Bound || !cfg.Enabled || cfg.TGChatID == "" {
			continue
		}
		if eventKey == "order_paid" && !cfg.Events.OrderPaid {
			continue
		}
		if eventKey == "delivery_result" && !cfg.Events.DeliveryResult {
			continue
		}
		if eventKey == "redemption_update" && !cfg.Events.RedemptionUpdate {
			continue
		}
		if eventKey == "withdraw_update" && !cfg.Events.WithdrawUpdate {
			continue
		}
		chatID = cfg.TGChatID
		break
	}
	tgNotifyMu.Unlock()
	if chatID != "" {
		go func() { _ = SendTelegramText(chatID, text) }()
	}
}

func (h *UserHandler) requireActiveReseller(c *gin.Context) (uint, bool) {
	userID, ok := ginutil.GetUserID(c)
	if !ok {
		return 0, false
	}
	if h.management == nil {
		response.Error(c, response.CodeForbidden, "仅已开通的分站站长可使用 Telegram 通知功能")
		return 0, false
	}
	profile, _, _, err := h.management.GetUserManagementSnapshot(userID)
	if err != nil || profile == nil || profile.Status != "active" {
		response.Error(c, response.CodeForbidden, "仅已开通的分站站长可使用 Telegram 通知功能")
		return 0, false
	}
	tgNotifyMu.Lock()
	loadTGNotifyStoreLocked()
	if cfg, exists := tgNotifyStore[userID]; exists && cfg.ResellerID != profile.ID {
		cfg.ResellerID = profile.ID
		saveTGNotifyStoreLocked()
	}
	tgNotifyMu.Unlock()
	return userID, true
}

// GetTelegramNotify 获取分站站长 TG 通知配置
func (h *UserHandler) GetTelegramNotify(c *gin.Context) {
	userID, ok := h.requireActiveReseller(c)
	if !ok {
		return
	}
	response.Success(c, getOrInitTGNotify(userID))
}

// UpdateTelegramNotify 保存分站站长 TG 通知事件开关
func (h *UserHandler) UpdateTelegramNotify(c *gin.Context) {
	userID, ok := h.requireActiveReseller(c)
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
	saveTGNotifyStoreLocked()
	out := *cfg
	tgNotifyMu.Unlock()
	response.Success(c, &out)
}

// CreateTelegramBindToken 生成一次性 TG 绑定口令与深链
func (h *UserHandler) CreateTelegramBindToken(c *gin.Context) {
	userID, ok := h.requireActiveReseller(c)
	if !ok {
		return
	}
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	token := "bind_" + hex.EncodeToString(buf)
	tgNotifyMu.Lock()
	tgBindTokens[token] = pendingBindToken{UserID: userID, ExpiresAt: time.Now().Add(15 * time.Minute)}
	tgNotifyMu.Unlock()
	botUsername := defaultBotUsername()
	response.Success(c, gin.H{
		"token":        token,
		"bot_username": botUsername,
		"deep_link":    "https://t.me/" + botUsername + "?start=" + token,
	})
}

// UnbindTelegramNotify 解除分站站长 TG 绑定
func (h *UserHandler) UnbindTelegramNotify(c *gin.Context) {
	userID, ok := h.requireActiveReseller(c)
	if !ok {
		return
	}
	_ = getOrInitTGNotify(userID)
	tgNotifyMu.Lock()
	cfg := tgNotifyStore[userID]
	cfg.Bound = false
	cfg.TGChatID = ""
	cfg.TGUsername = ""
	saveTGNotifyStoreLocked()
	out := *cfg
	tgNotifyMu.Unlock()
	response.Success(c, &out)
}

// SendTelegramNotifyTest 发送真实测试推送
func (h *UserHandler) SendTelegramNotifyTest(c *gin.Context) {
	userID, ok := h.requireActiveReseller(c)
	if !ok {
		return
	}
	cfg := getOrInitTGNotify(userID)
	if !cfg.Bound || cfg.TGChatID == "" {
		response.Error(c, response.CodeBadRequest, "请先绑定 Telegram 账号")
		return
	}
	msg := "🔔 雪糕 AI 分站通知测试\n\n您的分站 Telegram 实时通知已连通，后续订单、发卡、核销与提现动态将第一时间推送至此。"
	if err := SendTelegramText(cfg.TGChatID, msg); err != nil {
		response.Error(c, response.CodeBadRequest, "测试消息发送失败："+err.Error())
		return
	}
	response.Success(c, gin.H{"sent": true})
}
