# 生产环境上线交接文档（2026-12-02 大额支付宝分笔充余额阈值调为 ¥2000）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-split-2000`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/96-split-alipay-2000.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：`frontend/user/src/templates/xgai/Checkout.vue`
- **改动**：将 `SplitAlipayRechargeCard` 的 `:chunk-limit` 从 `1000` 调整为 `2000`（仅订单金额 > ¥2,000 时展示分笔充余额卡片，单笔上限 ¥2,000，例如 ¥2,200 拆成 ¥2,000 + ¥200 两笔）。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/96-split-alipay-2000.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
