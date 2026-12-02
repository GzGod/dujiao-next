# 生产环境上线交接文档（2026-12-03 独立结算页 /checkout 布局重构）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-checkout-layout`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zz-checkout-layout.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：`frontend/user/src/templates/xgai/Checkout.vue`
- **改动要点**：
  1. **左操作 / 右汇总重新分工**：将「支付方式（含钱包余额、支付宝/USDT 通道、大额分笔充余额卡片）」从右栏移至左栏主操作区，首屏即可直接选择，内嵌弹窗模式通过 `order: 2` 保持原位不受影响。
  2. **右栏吸顶精简**：右栏固定 `position: sticky`，自动隐藏所有 `0.00` 的无效优惠行（优惠券/活动价/批发价），只展示真实生效项、应付总额、协议与提交按钮，一屏完整呈现。
  3. **顶部收紧**：标题与步骤条同行左右排布，显著减少首屏垂直留白。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zz-checkout-layout.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
