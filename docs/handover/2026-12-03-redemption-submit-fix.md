# 生产环境上线交接文档（2026-12-03 修复核销提交 handleAliasSubmit 返回 success 无法进第 4 步）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-redeem-submit-fix`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzz-redeem-submit-fix.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **根因**：`internal/bootstrap/upstreamapi/redemption_proxy.go` 中 `handleAliasSubmit` 仍按 `parsed.OK` 判断上游 `/submit-with-receipt` 是否成功，而上游返回 `status_code: 0`（无 `ok` 字段），导致提交实际已成功却透传成 `{"status_code":200,"msg":"success"}`，前端报错 `success` 无法进入第 4 步实时进度。
- **修复**：同时兼容 `parsed.OK` 与 `parsed.StatusCode != nil && *parsed.StatusCode == 0`。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzz-redeem-submit-fix.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
