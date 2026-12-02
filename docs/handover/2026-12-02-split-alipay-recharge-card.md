# 生产环境上线交接文档（2026-12-02 商品卡片内大额支付宝分笔充余额）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-split-alipay`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/94-split-alipay.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **新增组件**：`frontend/user/src/components/SplitAlipayRechargeCard.vue`
- **接入页面**：`frontend/user/src/templates/xgai/Checkout.vue`（同时覆盖商品快捷弹窗与结算页）
- **核心逻辑**：
  1. 保留支付宝直付不禁用；当订单金额 **> ¥1,000** 且存在支付宝通道时，在支付方式下方自动展示可折叠的「大额防风控 · 支付宝分笔充余额（每笔 ≤ ¥1,000）」卡片。
  2. 未登录点击「登录账号并分笔充值 →」触发登录。
  3. 已登录实时显示当前余额、还差金额及预计笔数，点击「支付宝充值本笔 ¥XXXX」直接在卡片内生成支付宝二维码并每 3 秒轮询到账状态；到账后自动刷新钱包余额，余额足够时自动勾选「使用钱包余额」直接下单。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/94-split-alipay.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
