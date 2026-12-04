# 生产环境上线交接文档（2026-12-04 手动标记退款 manual-refund 同步联动上游退单废码）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-manual-refund`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzzzzzzz-manual-refund.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **根因**：此前仅在 `AdminRefundOrderToWallet`（`refund-to-wallet`）触发了 `OnOrderRefunded`，未在 `AdminManualRefundOrder`（`manual-refund` / 后台「标记退款」）触发。
- **修复**：
  1. 已对漏退单 `#90`（`AP20261204073700701D52BBA89AB80B` / `DJ20261204073648564458-01`）手动执行上游退单废码，`¥108.35` 已退回上游钱包、原码已销毁。
  2. `internal/modules/order/transport/http/admin_refund_handler.go`：在 `AdminManualRefundOrder` 同样调用 `h.OnOrderRefunded(order)`，以后无论点「退款到钱包」还是「标记退款」都会自动联动上游退单废码。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzzzzzzz-manual-refund.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
