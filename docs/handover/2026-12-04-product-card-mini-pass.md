# 生产环境上线交接文档（2026-12-04 商品卡片升级：去横线/官方原价 + 右侧迷你会员卡）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-card-pass`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzzzzz-card-pass.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：`frontend/user/src/templates/xgai/components/XgaiProductCard.vue`
- **视觉升级**：
  1. 去掉卡片中间横线（`border-top: none`）；
  2. 去掉「官方约 ¥XX」删除线原价，保留绿色「比官方省 ¥XX」标签；
  3. 在价格行右侧新增**迷你渐变会员卡（`.xpc__pass`）**：按套餐档位自动匹配专属渐变色（Go 翠青绿、Plus 冰蓝、Pro 100/200 紫靛、Pro 500 极光青蓝、Claude 暖橙金、Gemini 蓝紫、IP/接码 深海青），带左下角品牌+套餐名、右下角淡水印与右侧磨砂圆章图标，悬浮时轻盈上浮微缩放。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzzzzz-card-pass.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
