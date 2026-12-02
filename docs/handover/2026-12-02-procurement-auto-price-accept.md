# 生产环境上线交接文档（2026-12-02 采购供货价变动自动保利发货）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-proc-price`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/93-proc-price-accept.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **问题根因**：上游商品供货价变动后，本地缓存的 `sku_mappings.upstream_price` 仍是旧报价，采购提交 `expected_unit_price` 时被上游返回 `price_changed`（`供货价已变化，请重新确认报价`）直接拒单，即使仍有充足利润也不会自动发货。
- **改动文件**：
  - `internal/modules/procurement/contract/types.go`：新增 `LivePriceFetcher` 可选能力接口。
  - `internal/modules/procurement/infrastructure/upstreamgateway/gateway.go`：实现 `FetchLiveSKUPrice`，从上游实时拉取指定 SKU 的最新供货价与币种。
  - `internal/modules/procurement/application/submit.go`：遇到 `price_changed` 时实时拉取最新上游供货价，计算 `新单价 × 数量`：
    - 若 **总成本 ≤ 本地售价（有利润/不亏本）**：自动更新 `expected_unit_price` 并立即重提上游采购发货；
    - 若 **总成本 > 本地售价（会亏本）**：拦截并记录明确报错（`上游供货价已涨至 X（总成本 Y 高于售价 Z），为避免亏本已拦截`）。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/93-proc-price-accept.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
