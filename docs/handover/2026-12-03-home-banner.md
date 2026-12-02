# 生产环境上线交接文档（2026-12-03 首页 Banner 区接入与上架）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-home-banner`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99z-home-banner.conf`（注意：systemd 按字典序加载，`100-*` 会排在 `99-*` 之前被覆盖，已更名为 `99z-home-banner.conf`）
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **前端改动**：`frontend/user/src/templates/xgai/Home.vue`
  - 在标题区（`.xshop-intro`）与商品分类栏（`#products`）之间接入后台 `bannerAPI.list({ position: 'home_hero', limit: 10 })`；
  - 后台无启用 Banner 时自动隐藏不占位；多张 Banner 时展示底部切换圆点。
- **线上资源与数据**：
  - 上传海报至 `/var/lib/aishop-live/uploads/banner/2026/12/cambodia-mac-mini-banner.jpg`；
  - 在 `aishop_production.banners` 新增 `id=1`（`position='home_hero'`，「柬埔寨 Mac mini 租赁」，点击跳转 `https://t.me/xuegaozhanshen`，后续可直接在管理后台「Banner 管理」随时换图、改链接或下架）。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/100-home-banner.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
