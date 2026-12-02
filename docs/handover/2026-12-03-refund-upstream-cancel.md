# 生产环境上线交接文档（2026-12-03 后台退款联动上游退单废码）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-refund-upstream`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99-refund-upstream.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`，并对历史漏退采购单 `#70`（`AP20261202155244879BB5C7A97FDDA5`）执行上游退单废码。

---

## 2. 本次上线内容

- **根因**：后台「退款到钱包」（`POST /api/v1/admin/orders/:id/refund-to-wallet`）此前仅退本地余额，未联动上游采购单，导致本地已退款但上游仍已扣款、原核销码仍有效。
- **改动文件**：
  - `internal/modules/procurement/application/manual.go`：`CancelManual` 支持 `fulfilled` 状态的采购单，调用 `CancelOrderByNo` 向上游 GPTGET 发起未核销码退单销毁。
  - `internal/modules/order/transport/http/admin_refund_handler.go`：新增 `OnOrderRefunded` 回调钩子。
  - `internal/bootstrap/order/wiring.go`：将 `AdminRefundHandler.OnOrderRefunded` 连接到 `ProcurementService.CancelManual`，本地退款成功后自动遍历主单及子单关联的 `accepted`/`fulfilled` 采购单执行上游退单废码。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99-refund-upstream.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
