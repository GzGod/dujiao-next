# 生产环境上线交接文档（2026-12-03 修复子订单上游交付 record not found 缺陷）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-lifecycle-fix`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzz-lifecycle-fix.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`，并核实采购单 `#76` / `#77` 恢复发码。

---

## 2. 本次上线内容

- **根因**：`08:01 UTC` 发布的 `99zzzz-order-read.conf`（`0300f87`）未包含本地未提交的 `internal/modules/procurement/infrastructure/gormstore/lifecycle.go` 修复（`locked = lifecycleOrderRecord{}`），导致所有带父订单的子单在 `CreateUpstreamFulfillment` 时 GORM 用父单主键约束查子单报 `record not found`，采购单停在 `accepted`、订单停在 `fulfilling`。
- **修复**：提交 `lifecycle.go` 修复并基于最新完整代码重新编译上线。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzz-lifecycle-fix.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
