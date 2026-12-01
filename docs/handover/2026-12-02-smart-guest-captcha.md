# 生产环境上线交接文档（2026-12-02 智能游客下单验证码）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-smart-captcha`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/92-smart-captcha.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

1. **数据库配置调整**：
   - `aishop_production.settings` 中 `captcha_config.scenes.guest_create_order` 已改为 `false`，正常游客下单默认**不显示验证码**。
2. **后端按 IP 频率自动触发验证码**：
   - `internal/modules/captcha/application/service.go`：新增 `VerifyForced`，用于在风控阈值触发时强制校验验证码（忽略 `scenes` 开关）。
   - `internal/bootstrap/order/adapters.go`：`VerifyGuestCreateOrder` 新增按 IP 的 10 分钟滑动窗口计数；同一 IP 10 分钟内前 5 次游客下单免验证码，**第 6 次起自动要求验证码**。
3. **前端动态弹出 + 单行紧凑 UI**：
   - `frontend/user/src/composables/useCheckout.ts`：新增 `guestCaptchaTriggered`，当后端返回 `400102`/`400103` 或验证码错误时自动展开验证码输入框并刷新。
   - `frontend/user/src/components/captcha/ImageCaptcha.vue`：改为**单行左右紧凑布局**（左侧输入框 + 右侧可点击刷新的验证码图，hover 显示「换一张」），不再占用两行高度或遮挡提交按钮。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/92-smart-captcha.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
