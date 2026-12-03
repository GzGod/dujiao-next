# 生产环境上线交接文档（2026-12-03 A1 失败归库后客户自助重新提交 Session）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-a1-resubmit`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzzz-a1-resubmit.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：`internal/bootstrap/upstreamapi/redemption_proxy.go`
- **改动要点**：
  1. `handleAliasVerify` / `handleAliasProgress`：原客户手持的 **A1** 核销码在公开网关返回 `failed` / `can_submit: false` 时，后端自动通过代理签名接口 `InspectRedemption` 查询上游真实归库状态：
     - 若上游已释放（`release_status == "released"` 且 `release_generation >= 1`）：向前端返回 `can_submit: true, status: "needs_action", reason: "needs_info"`，核销页自动开放重新提交 Session 窗口（支持换号），无需客户找客服；
     - 若上游仍在核账/回款（`checking` / `awaiting_original_stop`）：返回 `processing` 提示稍后刷新。
  2. `handleAliasSubmit`：A1 处于 `released` 状态提交时，自动走代理签名接口 `POST /orders/:order_no/retry` 完成新轮认领与回执下发。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzzz-a1-resubmit.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
