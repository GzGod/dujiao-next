# 生产环境上线交接文档（2026-12-04 新增 Mac 租赁独立分组）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-mac-cat`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/99zzzzzzzzz-mac-cat.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **数据库**：
  - 在 `aishop_production.categories` 新增 `id=7`（`slug='mac-rental'`，「Mac 租赁」）；
  - 将商品 `id=44`（`mac-mini-claude-ultra-monthly`）的 `category_id` 从 `3` 移至 `7`；
  - 同步停用并软删 `banners` `id=1`。
- **前端改动**：
  - `frontend/user/src/utils/aiBrand.ts`：`GROUP_ORDER` 与 `storefrontGroup` 新增 `'mac'` 分组（识别 `slug === 'mac-rental'`）。
  - `frontend/user/src/templates/xgai/Home.vue`：首页商品标签栏新增「Mac 租赁」分组标签（无上架商品时自动隐藏）。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/99zzzzzzzzz-mac-cat.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
