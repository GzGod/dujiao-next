package upstreamwiring

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/dujiao-next/internal/app/container"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/upstream"
	"github.com/gin-gonic/gin"
)

const codexgoRedeemBaseURL = "https://www.codexgo.shop/redeem-api/codes"

type aliasLookupRepo interface {
	GetAliasByCode(aliasCode string) (*procurementdomain.RedemptionAlias, error)
}

type pilotRetryAdapter interface {
	InspectRedemption(context.Context, string) (*procurementcontract.RedemptionState, error)
	RetryRedemption(context.Context, string, procurementcontract.RedemptionRetryRequest) (*procurementcontract.RedemptionRetryResult, error)
}

// TryHandleAliasRedemption intercepts /api/v1/public/redemptions/:operation when the
// submitted code is a managed alias (A1/A2). Returns true if handled, false to fall
// back to the legacy raw-code proxy.
func TryHandleAliasRedemption(
	c *gin.Context,
	app *container.Container,
	riskCheck func(context.Context, [sha256.Size]byte, string) (bool, error),
) bool {
	op := c.Param("operation")
	if op != "verify" && op != "submit" && op != "progress" {
		return false
	}
	if app == nil || app.ProcurementOrderRepo == nil {
		return false
	}
	repo := app.ProcurementOrderRepo
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		return false
	}
	// Restore body in case we fall back to legacy handler
	c.Request.Body = io.NopCloser(bytes.NewReader(body))

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return false
	}
	var code string
	if err := json.Unmarshal(payload["code"], &code); err != nil {
		return false
	}
	code = strings.TrimSpace(strings.ToUpper(code))
	if code == "" {
		return false
	}
	alias, err := repo.GetAliasByCode(code)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": "暂时无法核实核销码状态，请稍后再试。"})
		return true
	}
	if alias == nil {
		return false
	}

	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")

	// Revoked / refunded / consumed alias is strictly isolated from any newer buyer.
	if alias.Status != "active" {
		c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "该核销码已停用或已失效，请勿重复使用。"})
		return true
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 35*time.Second)
	defer cancel()

	switch op {
	case "verify":
		// Silent trap: record verify evidence (IP/UA) if the code is under risk hold, without alerting the caller.
		if riskCheck != nil {
			riskCtx, riskCancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			_, _ = riskCheck(riskCtx, sha256.Sum256([]byte(alias.AliasCode)), "")
			_, _ = riskCheck(riskCtx, sha256.Sum256([]byte(alias.RawCode)), "")
			riskCancel()
		}
		handleAliasVerify(c, ctx, app, alias)
	case "progress":
		handleAliasProgress(c, ctx, app, alias)
	case "submit":
		handleAliasSubmit(c, ctx, app, alias, payload, riskCheck)
	}
	return true
}

func aliasReceiptCookieName(aliasCode string) string {
	sum := sha256.Sum256([]byte("xgai-receipt:" + aliasCode))
	return "xgai_rr_" + hex.EncodeToString(sum[:8])
}

func setReceiptCookie(c *gin.Context, aliasCode, receipt string, maxAge int) {
	if receipt == "" {
		return
	}
	if maxAge <= 0 {
		maxAge = 7 * 24 * 3600
	}
	secure := c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(aliasReceiptCookieName(aliasCode), receipt, maxAge, "/api/v1/public/redemptions", "", secure, true)
}

func openPilotAdapter(app *container.Container, connectionID uint) (pilotRetryAdapter, error) {
	conn, err := app.SiteConnectionService.GetByID(connectionID)
	if err != nil || conn == nil {
		return nil, fmt.Errorf("connection unavailable")
	}
	adapter, err := app.SiteConnectionService.GetAdapter(conn)
	if err != nil {
		return nil, err
	}
	pa, ok := adapter.(pilotRetryAdapter)
	if !ok {
		return nil, fmt.Errorf("adapter does not support pilot operations")
	}
	return pa, nil
}

func tryInspectReleasedState(ctx context.Context, app *container.Container, alias *procurementdomain.RedemptionAlias) (pilotRetryAdapter, *procurementcontract.RedemptionState) {
	if app == nil || alias == nil || alias.ConnectionID == 0 || strings.TrimSpace(alias.UpstreamOrderNo) == "" {
		return nil, nil
	}
	adapter, err := openPilotAdapter(app, alias.ConnectionID)
	if err != nil || adapter == nil {
		return nil, nil
	}
	state, err := adapter.InspectRedemption(ctx, alias.UpstreamOrderNo)
	if err != nil || state == nil {
		return adapter, nil
	}
	return adapter, state
}

func isReleasedAndResubmittable(state *procurementcontract.RedemptionState) bool {
	if state == nil ||
		state.Progress == "destroyed" ||
		state.Financial == "refunded" ||
		state.ReleaseMode == "refund_only" ||
		state.ActionRequired == "refund_only" ||
		state.RedemptionVersion < 1 {
		return false
	}
	return state.ActionRequired == "replace_session" ||
		state.ActionRequired == "retry_or_refund" ||
		state.CanRetry ||
		(state.ReleaseStatus == "released" && state.ReleaseGeneration >= 1)
}

func handleAliasVerify(c *gin.Context, ctx context.Context, app *container.Container, alias *procurementdomain.RedemptionAlias) {
	if alias.ReleaseGeneration >= 1 {
		adapter, err := openPilotAdapter(app, alias.ConnectionID)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": "上游服务暂不可用"})
			return
		}
		state, err := adapter.InspectRedemption(ctx, alias.UpstreamOrderNo)
		if err != nil || state == nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "暂时无法查询核销码状态"})
			return
		}
		if state.CodeValid && state.ReleaseStatus == "released" && state.ReleaseMode != "refund_only" &&
			state.ReleaseGeneration == alias.ReleaseGeneration && state.RedemptionVersion >= 1 {
			c.JSON(http.StatusOK, gin.H{
				"status_code": 0,
				"data": gin.H{
					"can_submit": true,
					"status":     "inactive",
					"version":    state.RedemptionVersion,
					"destroyed":  false,
				},
			})
			return
		}
		status := "unavailable"
		if state.ReleaseStatus == "occupied" {
			status = "processing"
		} else if state.ReleaseStatus == "consumed" {
			status = "completed"
		}
		c.JSON(http.StatusOK, gin.H{
			"status_code": 0,
			"data": gin.H{
				"can_submit": false,
				"status":     status,
				"version":    state.RedemptionVersion,
				"destroyed":  state.Progress == "destroyed",
			},
		})
		return
	}

	// Initial alias A1: proxy to codexgo /verify using raw code A
	respStatus, data, err := postCodexgoJSON(ctx, "/verify", map[string]interface{}{"code": alias.RawCode})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "核销网关暂不可用"})
		return
	}
	// If codexgo says failed/cannot submit, check signed agent API to see if upstream already released the code for self-service retry.
	var peek struct {
		StatusCode *int                   `json:"status_code"`
		Data       map[string]interface{} `json:"data"`
	}
	if respStatus == http.StatusOK && json.Unmarshal(data, &peek) == nil && peek.StatusCode != nil && *peek.StatusCode == 0 && peek.Data != nil {
		canSubmit, _ := peek.Data["can_submit"].(bool)
		if !canSubmit {
			if _, state := tryInspectReleasedState(ctx, app, alias); state != nil {
				if isReleasedAndResubmittable(state) {
					productName, _ := peek.Data["product_name"].(string)
					c.JSON(http.StatusOK, gin.H{
						"status_code": 0,
						"data": gin.H{
							"can_submit":   true,
							"status":       "needs_action",
							"reason":       "needs_info",
							"version":      state.RedemptionVersion,
							"destroyed":    false,
							"product_name": productName,
							"public_note":  "上次办理未扣款失败，请重新获取并提交 Session（支持更换账号）",
						},
					})
					return
				}
				if state.ReleaseStatus == "checking" || state.ReleaseStatus == "awaiting_original_stop" {
					productName, _ := peek.Data["product_name"].(string)
					c.JSON(http.StatusOK, gin.H{
						"status_code": 0,
						"data": gin.H{
							"can_submit":   false,
							"status":       "processing",
							"version":      state.RedemptionVersion,
							"destroyed":    false,
							"product_name": productName,
							"public_note":  "正在核实原交易状态，请稍后刷新进度",
						},
					})
					return
				}
			}
		}
	}
	relayCodexgoResponse(c, respStatus, data)
}

func handleAliasProgress(c *gin.Context, ctx context.Context, app *container.Container, alias *procurementdomain.RedemptionAlias) {
	respStatus, data, err := postCodexgoJSON(ctx, "/progress", map[string]interface{}{
		"code": alias.RawCode,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "核销网关暂不可用"})
		return
	}
	var peek struct {
		StatusCode *int                   `json:"status_code"`
		Data       map[string]interface{} `json:"data"`
	}
	if respStatus == http.StatusOK && json.Unmarshal(data, &peek) == nil && peek.StatusCode != nil && *peek.StatusCode == 0 && peek.Data != nil {
		st, _ := peek.Data["status"].(string)
		canSubmit, _ := peek.Data["can_submit"].(bool)
		if st == "needs_action" && !canSubmit {
			if _, state := tryInspectReleasedState(ctx, app, alias); state != nil {
				productName, _ := peek.Data["product_name"].(string)
				if isReleasedAndResubmittable(state) {
					c.JSON(http.StatusOK, gin.H{
						"status_code": 0,
						"data": gin.H{
							"status":          "needs_action",
							"reason":          "needs_info",
							"can_submit":      true,
							"version":         state.RedemptionVersion,
							"product_name":    productName,
							"action_required": state.ActionRequired,
							"action_message":  state.ActionMessage,
						},
					})
					return
				}
				if state.ReleaseStatus == "checking" || state.ReleaseStatus == "awaiting_original_stop" {
					c.JSON(http.StatusOK, gin.H{
						"status_code": 0,
						"data": gin.H{
							"status":       "processing",
							"product_name": productName,
						},
					})
					return
				}
			}
		}
	}
	relayCodexgoResponse(c, respStatus, data)
}

func handleAliasSubmit(
	c *gin.Context,
	ctx context.Context,
	app *container.Container,
	alias *procurementdomain.RedemptionAlias,
	payload map[string]json.RawMessage,
	riskCheck func(context.Context, [sha256.Size]byte, string) (bool, error),
) {
	var email, session string
	var consent, crossDevice bool
	var version int
	_ = json.Unmarshal(payload["email"], &email)
	_ = json.Unmarshal(payload["session"], &session)
	_ = json.Unmarshal(payload["consent"], &consent)
	_ = json.Unmarshal(payload["cross_device"], &crossDevice)
	_ = json.Unmarshal(payload["version"], &version)

	if len(email) > 254 {
		email = ""
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		email = ""
	}
	if email == "" || strings.TrimSpace(session) == "" || !consent {
		c.JSON(http.StatusBadRequest, gin.H{"status_code": 400, "msg": "请确认账号邮箱、完整 Session 并勾选同意声明。"})
		return
	}

	// Run anti-fraud risk check on both alias and raw code
	if riskCheck != nil {
		riskCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		blockedAlias, err1 := riskCheck(riskCtx, sha256.Sum256([]byte(alias.AliasCode)), email)
		blockedRaw, err2 := riskCheck(riskCtx, sha256.Sum256([]byte(alias.RawCode)), email)
		cancel()
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": "暂时无法核实核销状态，请稍后再试。"})
			return
		}
		if blockedAlias || blockedRaw {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "该核销码已触发平台反诈核验，请联系客服处理。"})
			return
		}
	}

	// Secondary sale (A2, release_generation >= 1) OR A1 that was released for self-service retry
	if alias.ReleaseGeneration >= 1 {
		adapter, err := openPilotAdapter(app, alias.ConnectionID)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "msg": "上游服务暂不可用"})
			return
		}
		state, err := adapter.InspectRedemption(ctx, alias.UpstreamOrderNo)
		if err != nil || state == nil {
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "暂时无法核实库存状态，请稍后重试。"})
			return
		}
		if !state.CodeValid || state.ReleaseStatus != "released" || state.ReleaseMode == "refund_only" ||
			state.ReleaseGeneration != alias.ReleaseGeneration || state.RedemptionVersion < 1 {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "该核销码状态已变更，请刷新查询进度或联系客服。"})
			return
		}
		reqSum := sha256.Sum256([]byte(fmt.Sprintf("retry:%s:%d:%d:%s", alias.UpstreamOrderNo, alias.ReleaseGeneration, state.RedemptionVersion, email)))
		retryResp, err := adapter.RetryRedemption(ctx, alias.UpstreamOrderNo, procurementcontract.RedemptionRetryRequest{
			RequestID:         "xgai-retry-" + hex.EncodeToString(reqSum[:12]),
			ReleaseGeneration: alias.ReleaseGeneration,
			RedemptionVersion: state.RedemptionVersion,
			Session:           session,
			Email:             email,
			Consent:           true,
		})
		if err != nil {
			if status, code, msg, ok := upstream.UpstreamErrorCode(err); ok {
				if status == http.StatusConflict {
					c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": fmt.Sprintf("提交冲突（%s）：请先查询进度，切勿重复提交。", code)})
					return
				}
				c.JSON(http.StatusBadGateway, gin.H{"status_code": status, "msg": msg})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "结果无法确认，请查询进度，不要重复提交。"})
			return
		}
		if retryResp.RedemptionReceipt != "" {
			setReceiptCookie(c, alias.AliasCode, retryResp.RedemptionReceipt, retryResp.ReceiptMaxAge)
		}
		c.JSON(http.StatusOK, gin.H{
			"status_code": 0,
			"data": gin.H{
				"submitted": retryResp.RetrySubmitted,
			},
		})
		return
	}

	// If A1 was already released by upstream (failed_unpaid / needs_info / account_risk_restricted / agent_paused),
	// submit directly via signed POST /orders/:order_no/retry so the user can self-service resubmit without contacting support.
	if adapter, state := tryInspectReleasedState(ctx, app, alias); adapter != nil && isReleasedAndResubmittable(state) {
		retryResp, retryErr := adapter.RetryRedemption(ctx, alias.UpstreamOrderNo, procurementcontract.RedemptionRetryRequest{
			RequestID:         fmt.Sprintf("a1-retry-%d-%d-%d", alias.ID, state.ReleaseGeneration, state.RedemptionVersion),
			ReleaseGeneration: state.ReleaseGeneration,
			RedemptionVersion: state.RedemptionVersion,
			Session:           session,
			Email:             email,
			Consent:           true,
		})
		if retryErr != nil {
			c.JSON(http.StatusConflict, gin.H{"status_code": 409, "msg": "重新提交失败，请刷新进度后重试或联系客服。"})
			return
		}
		if retryResp.RedemptionReceipt != "" {
			setReceiptCookie(c, alias.AliasCode, retryResp.RedemptionReceipt, retryResp.ReceiptMaxAge)
		}
		c.JSON(http.StatusOK, gin.H{
			"status_code": 0,
			"data": gin.H{
				"submitted": retryResp.RetrySubmitted,
			},
		})
		return
	}

	// Initial alias (A1, release_generation == 0): forward to codexgo /submit-with-receipt
	reqBody := map[string]interface{}{
		"code":    alias.RawCode,
		"version": version,
		"session": session,
		"email":   email,
		"consent": true,
	}
	if crossDevice {
		reqBody["cross_device"] = true
	} else if receiptCookie, err := c.Cookie(aliasReceiptCookieName(alias.AliasCode)); err == nil && receiptCookie != "" {
		reqBody["receipt"] = receiptCookie
	}

	respStatus, rawResp, err := postCodexgoJSON(ctx, "/submit-with-receipt", reqBody)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "结果无法确认，请查询进度，不要重复提交。"})
		return
	}
	var parsed struct {
		OK         bool                   `json:"ok"`
		StatusCode *int                   `json:"status_code"`
		Msg        string                 `json:"msg"`
		Data       map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "核销网关响应异常"})
		return
	}
	isSuccess := parsed.OK || (parsed.StatusCode != nil && *parsed.StatusCode == 0)
	if respStatus == http.StatusOK && isSuccess && parsed.Data != nil {
		if receipt, ok := parsed.Data["receipt"].(string); ok && receipt != "" {
			maxAge := 0
			if v, ok := parsed.Data["receipt_max_age"].(float64); ok {
				maxAge = int(v)
			}
			setReceiptCookie(c, alias.AliasCode, receipt, maxAge)
		}
		// Never expose raw receipt to browser JS
		delete(parsed.Data, "receipt")
		delete(parsed.Data, "receipt_max_age")
		if _, hasSubmitted := parsed.Data["submitted"]; !hasSubmitted {
			parsed.Data["submitted"] = true
		}
		c.JSON(http.StatusOK, gin.H{"status_code": 0, "data": parsed.Data})
		return
	}
	msg := parsed.Msg
	if msg == "" {
		msg = "提交失败，请查询进度或联系客服。"
	}
	c.JSON(respStatus, gin.H{"status_code": respStatus, "msg": msg})
}

func postCodexgoJSON(ctx context.Context, path string, body interface{}) (int, []byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, codexgoRedeemBaseURL+path, bytes.NewReader(encoded))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout:       35 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, data, err
}

func relayCodexgoResponse(c *gin.Context, respStatus int, raw []byte) {
	var parsed struct {
		StatusCode *int                   `json:"status_code"`
		Msg        string                 `json:"msg"`
		Data       map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status_code": 502, "msg": "核销网关响应异常"})
		return
	}
	if respStatus == http.StatusOK && parsed.StatusCode != nil && *parsed.StatusCode == 0 && parsed.Data != nil {
		if parsed.Data != nil {
			delete(parsed.Data, "code")
		}
		c.JSON(http.StatusOK, gin.H{"status_code": 0, "data": parsed.Data})
		return
	}
	if respStatus < 400 {
		respStatus = http.StatusBadGateway
	}
	msg := parsed.Msg
	if msg == "" {
		msg = "请求失败，请稍后重试。"
	}
	c.JSON(respStatus, gin.H{"status_code": respStatus, "msg": msg})
}
