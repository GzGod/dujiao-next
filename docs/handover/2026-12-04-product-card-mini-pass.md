# 生产环境上线交接文档（2026-12-04 商品卡片升级：卖点标签 + xuegaoAI 玻璃迷你卡）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-card-pass`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzzzzz-card-pass.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：
  - `frontend/user/src/templates/xgai/components/XgaiProductCard.vue`
  - `frontend/user/vite.config.ts`（支持 `VITE_DEV_PROXY_TARGET` 环境变量便于本地 UI 调试）
- **视觉升级**：
  1. 去掉卡片中间横线与「官方约 ¥XX」删除线原价，保留绿色「比官方省 ¥XX」标签；
  2. 原横线位置新增卖点短标签（例如 GPT Pro 100：`官方 $100/月` · `自动秒充` · `5倍额度`；Claude：`独享成品号` · `人工交付` · `质保首登`）；
  3. 价格右侧新增 **xuegaoAI 深色液态玻璃风格迷你卡**：半透玻璃底 + 1px 细边框 + 顶部高光 + 档位色径向氛围光 + 品牌原版 Logo（OpenAI `/images/brands/openai.svg`、Claude `/images/brands/claude.svg`）。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzzzzz-card-pass.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
