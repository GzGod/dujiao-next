# 生产环境上线交接文档（2026-12-02 修复商品弹窗提交按钮遮挡协议/提示）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-checkout-ui`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/95-checkout-ui-fix.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：`frontend/user/src/templates/xgai/Checkout.vue`
- **根因**：内嵌模式（`.xck--embedded`）下「提交订单并支付」按钮使用了 `position: absolute; bottom: 20px;`，当弹窗内容增加（如分笔充余额卡片、验证码、发票勾选等）时，按钮直接盖在协议勾选框和提示条上。
- **修复**：改为正常文档流排版（`position: static; width: 100%; margin-top: 4px; min-height: 44px;`），彻底消除遮挡。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/95-checkout-ui-fix.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
