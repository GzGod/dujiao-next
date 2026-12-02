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

## 2026-12-03 · 首页 Claude 与 Gemini 分组（Codex）

- 主站公开目录返回 14 件商品，两款 Max 5X（ID 33、34）的分类均为 claude-accounts。原首页 Claude 标签依赖当前语言的标题；排序把 Claude、Gemini 和其他商品放在一起按价格排。
- 修改 frontend/user/src/utils/aiBrand.ts 和 xgai/Home.vue，标签与排序共用商品分组，优先采用后台分类。使用主站目录数据验证，Claude 组依次为 31、32、33、34、40，然后才是 Gemini 39。
- 新增 aiBrand.test.ts 回归用例，前端 85 项测试通过，生产构建成功。本次提交仅发布源码，未部署；无生产回滚操作。
