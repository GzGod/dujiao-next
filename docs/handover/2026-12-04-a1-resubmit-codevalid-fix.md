# 生产环境上线交接文档（2026-12-04 修复 A1 归库自助重提误判 CodeValid 为 false）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-a1-resubmit-v2`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzzzzzz-a1-resubmit-v2.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，并实测 `XGAI-E4WK-WBX6-MXDN-NZMS-A265` 的 `/verify` 与 `/progress`。

---

## 2. 本次上线内容

- **根因**：`internal/bootstrap/upstreamapi/redemption_proxy.go` 的 `isReleasedAndResubmittable` 要求 `state.CodeValid == true`，但 `InspectRedemption` 调用的是 `GET /orders/:order_no`（该接口返回 `release_status="released"`、`release_generation`、`redemption_version`，不返回 `code_valid` 字段），导致 `state.CodeValid` 恒为 `false`，A1 自助重提分支永远不触发。
- **修复**：改为校验 `ReleaseStatus == "released" && ReleaseMode != "refund_only" && Progress != "destroyed" && Financial != "refunded" && ReleaseGeneration >= 1 && RedemptionVersion >= 1`。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzzzzzz-a1-resubmit-v2.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
