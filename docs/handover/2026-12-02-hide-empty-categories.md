# 生产环境上线交接文档（2026-12-02 自动隐藏无上架商品的空分类）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-hide-empty-cats`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/97-hide-empty-cats.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：`internal/modules/catalog/category/infrastructure/gormstore/store.go`
- **改动**：前台分类查询 `ListActive()` 增加过滤条件——仅返回名下（含子分类）至少有 1 个上架商品（`is_active = true AND deleted_at IS NULL`）的分类。
  - 当前无上架商品的分组（如 `KYC/门户验证`、`XAI`）前台自动隐藏；
  - 后续重新上架商品后，分组自动恢复显示；
  - 管理后台（`List()`）不受影响，仍可正常管理所有分组。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/97-hide-empty-cats.conf && systemctl daemon-reload && systemctl restart aishop-live'
```
