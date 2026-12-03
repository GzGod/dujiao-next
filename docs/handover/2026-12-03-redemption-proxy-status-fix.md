# 生产环境上线交接文档（2026-12-03 修复核销代理返回 status_code:200/success 缺陷）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-redeem-proxy-fix`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzz-redeem-proxy-fix.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`POST https://redeem.xuegaogx.cc/api/v1/redemptions/verify`（`XGAI-XXBN-5E4U-XKVA-BT99-CCEH`）返回 `status_code: 0` 且含完整 `data`。

---

## 2. 本次上线内容

- **根因**：`08:44 UTC` 发布的 `aishop-atomic-0b850c4` 从 git commit 构建，未包含本地未提交的 `internal/bootstrap/upstreamapi/redemption_proxy.go` 修复。旧版 `relayCodexgoResponse` 判断 `parsed.OK`（布尔值），而上游 `codexgo.shop` 返回 `status_code: 0`（无 `ok` 字段），导致把成功响应误判为失败并原样透传 `{"msg":"success","status_code":200}`。
- **修复**：正式提交 `internal/bootstrap/upstreamapi/redemption_proxy.go`（按 `status_code == 0 && data != nil` 判断成功）并重新编译上线。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzz-redeem-proxy-fix.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
