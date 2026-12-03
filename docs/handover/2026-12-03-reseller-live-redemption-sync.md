# 生产环境上线交接文档（2026-12-03 分站订单实时同步上游核销进度 + 分站隐藏主站 Banner）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-reseller-sync`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzz-reseller-sync.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

1. **分站订单详情实时同步上游核销进度**：
   - `internal/modules/reseller/transport/http/user/user_order_handler.go`：新增 `RefreshRedemption` 钩子。
   - `internal/bootstrap/reseller/factory.go`：分站长查看/刷新订单详情时，若本地 `fulfillments.redemption_progress` 尚非终态（`completed`/`destroyed`），自动调 `GptgetAdapter.InspectRedemption` 查询上游真实 `progress_status` 并回写数据库，彻底解决分站后台长期卡在 `未使用` 的问题。
   - 线上已同步修正历史单 `DJ20261203031725953781-01`（`order_id=1106`）为 `completed`。
2. **分站自动隐藏主站专属 Banner**：
   - `frontend/user/src/templates/xgai/Home.vue`：`xbanner` 增加 `!appStore.isResellerTenant` 判断，避免主站 Mac mini 租赁等分站未上架商品的 Banner 在分站（如 `naiwa-ai.shop`）出现导致点击报「无商品链接」。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzz-reseller-sync.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
