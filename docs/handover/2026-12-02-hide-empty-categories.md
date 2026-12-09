# 生产环境上线交接文档（2026-12-02 自动隐藏无上架商品的空分类）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-hide-empty-tabs`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/98-hide-empty-tabs.conf`
- **验证结果**：上线后验证 `systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容

- **涉及文件**：
  - `internal/modules/catalog/category/infrastructure/gormstore/store.go`
  - `frontend/user/src/templates/xgai/Home.vue`（首页标签栏同样按实际在售商品动态过滤，无商品的分组标签自动隐藏）
- **改动**：前台分类查询 `ListActive()` 增加过滤条件——仅返回名下（含子分类）至少有 1 个上架商品（`is_active = true AND deleted_at IS NULL`）的分类。
  - 当前无上架商品的分组（如 `KYC/门户验证`、`XAI`）前台自动隐藏；
  - 后续重新上架商品后，分组自动恢复显示；
  - 管理后台（`List()`）不受影响，仍可正常管理所有分组。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/97-hide-empty-cats.conf && systemctl daemon-reload && systemctl restart aishop-live'
```

## 2026-12-03（北京时间）接码订单的后台发卡记录 · Codex

- **线上改动**：在 `aishop_production` 安装 PostgreSQL 触发器 `aishop_sms_received`。收到有效短信后，为能唯一匹配的接码商品订单写入一条已交付记录。首次写入仅含取号次数及时间信息。历史已交付单另通过 `scripts/herosms/backfill_receipts.sql` 补录一条。
- **延迟补录**：`aishop-sms-receipts.timer` 每分钟启动同名 service，执行 `/usr/local/share/aishop-sms-receipts/archive_expired_receipts.sql`。会话过期时间和收码时间均已过去至少 24 小时，才向匹配的交付记录补录历史码值。
- **部署边界**：本次部署的是数据库触发器、SQL 和 systemd 单元，仓库文件在 `scripts/herosms/`。主站二进制未随此次变更替换。`internal/bootstrap/herosms/` 中的 Go 改动及测试仅在本地；后续发布前需与生产触发器联合回归。
- **验证**：独立 PostgreSQL 测试库跑通即时记账、重复通知去重、到期前不补码、到期后重复执行只补一次。生产查到触发器已启用、定时器已启用、service 首次执行成功。未创建真实付费接码单。
- **回滚**：停用 `aishop-sms-receipts.timer` 并等待正在执行的 service 结束，然后在 `aishop_production` 依次执行 `DROP TRIGGER IF EXISTS aishop_sms_received ON public.herosms_activations` 和 `DROP FUNCTION IF EXISTS public.aishop_record_sms_receipt()`。已写入的交付记录保留。
- **前一条交接待核对**：空分类条目记录的生效 drop-in 是 `98-hide-empty-tabs.conf`，回滚示例写的是 `97-hide-empty-cats.conf`。如需回滚该功能，先用 `systemctl cat aishop-live.service` 核实实际配置。

## 2026-12-03 · 首页 Claude 与 Gemini 分组（Codex）

- 主站公开目录返回 14 件商品，两款 Max 5X（ID 33、34）的分类均为 claude-accounts。原首页 Claude 标签依赖当前语言的标题；排序把 Claude、Gemini 和其他商品放在一起按价格排。
- 修改 frontend/user/src/utils/aiBrand.ts 和 xgai/Home.vue，标签与排序共用商品分组，优先采用后台分类。使用主站目录数据验证，Claude 组依次为 31、32、33、34、40，然后才是 Gemini 39。
- 新增 aiBrand.test.ts 回归用例，前端 85 项测试通过，生产构建成功。本次提交仅发布源码，未部署；无生产回滚操作。

### b017555 主站部署验收
- 从独立提交构建用户前端（85 项测试通过）。主站 Nginx 将原 index-BHh5Gvq4.js 入口替换为 index-CcaFf-fa.js，发布目录 /var/www/aishop-releases/b017555，配置片段 /etc/nginx/snippets/aishop-b017555-assets.conf。仅主域名生效。下次整包发布应清理该覆盖。
- 独立构建后台遇到既有 apply_domain 类型错误；本次发布仅涉及用户前端，保留当前生产后台与 Go 二进制。线上 Chrome 验证商品分组顺序，Claude 筛选结果 5 件、含两款 Max 5X。
- 回滚时对照 /var/backups/zz-aishop-main.before-b017555 移除本次 include、Accept-Encoding 和 sub_filter 配置，nginx -t 通过后 reload。

### 2026-12-03 · 美国家宽 IP 商品缩略图
- 生产商品 38 原上传路径缺文件并返回 404。按仓库原 PNG 恢复旧路径，同时将该商品 images 更新为 /images/products/us-residential-ip-monthly.png，避开旧 URL 的 CDN 404 缓存。
- 已按商品接口返回的地址下载图片，比对仓库 PNG 字节一致。仅修改商品图片与上传文件。回滚图片字段时使用原路径 /uploads/product/2026/11/3a408f70-6daf-4fe1-978f-a09ef1bac579.png。

### 2026-12-03 · 后台订单列表刷新失败（本地修复）
- 生产 app.log 北京时间 15:50 多次记录“获取订单失败 / order update failed”，HTTP 仍为 200。1123、1129 两张已到商城截止时间的父单均有一次支付宝二维码风控记录、支付记录仍为 pending，超时 worker 记录 order cancel not allowed。
- 后台列表/详情移除读订单时同步执行的过期关单；由原超时任务核验渠道结果。刷新失败或请求过时不再提示刷新成功。不改生产订单、库存、余额。
- Go 订单应用和集成测试通过，新增覆盖列表/详情读取风控订单不查询网关、未确认不关单、确认后可关单。后台 43 项测试通过，fullstack 管理端构建成功。未推送部署。

### 2026-12-03 · 后台查单修复已部署
- main 提交 21f6e3e 修复查单，0300f87 补已有后台申请域名的可选类型，通过独立源码 fullstack 发布构建。
- 生产 aishop-live 运行 /usr/local/bin/aishop-order-read-0300f87，源站公共接口健康检查通过。同版本订单服务使用只读生产数据库验证 1123、1129 的管理详情和筛选列表，均返回 pending_payment。未用管理员登录会话点击页面。
- 回滚本次发布：移除 /etc/systemd/system/aishop-live.service.d/99zzzz-order-read.conf，daemon-reload 并重启 aishop-live；前一版本为 /usr/local/bin/aishop-reseller-sync。

### 2026-12-03 · GPT Plus 子单交付恢复
- 16:01 版本 0300f87 漏带此前未提交的子单查锁修复，收到上游交付后写本地记录报 record not found。3c74a96 使用空结构查询子单，线上进程为 /usr/local/bin/aishop-lifecycle-fix。
- 已按原采购记录 76、77 发起状态核对，生产回读两笔均 fulfilled，父子单均 delivered，各有一条非空交付记录，时间均为北京时间 16:32:50。未重新采购。回滚 3c74a96 会重新引入该问题。

### 2026-12-03 · 子单交付回归审计
- 远端 main 包含 3c74a96。生产快照中：已付待交付上游商品缺采购单 0；采购已完成缺发货记录 0；采购已完成但本地仍待交付 0。历史 accepted #29/#31 本地已交付且有记录，#30 本地已退款，未重新采购或改写。
- 新增 lifecycle_delivery_test.go，用真实 GORM 查询覆盖父单审核中、放行后对子单发原码、重复处理只产生一条记录。相同用例在 0300f87 返回 record not found；在独立检出 3c74a96 加入用例后采购模块测试全部通过。
- 遗留风险：回调缺交付内容仍可能推进采购终态；采购推进后本地订单状态更新错误未被处理。需要独立处理事务/幂等恢复。新测试和发布约定在本地，尚未推送。

### 2026-12-03 · 采购交付原子性（本地待发布）
- 空交付回调返回错误，自动卡密要求非空 payload，保留 accepted，由原采购单轮询重试。交付记录、采购状态、子单状态及父单汇总通过同一数据库事务写入；失败回滚，通知仅在事务提交后发送。原码二次销售的交付状态也使用同一事务。
- 回归用例注入父单汇总写入失败，核对采购仍 accepted、无残留发货记录，移除故障后用原单成功发码。以独立源码目录通过采购、上游测试及服务端构建。此次未部署，未真实下单。

### 2026-12-03 · 采购交付原子性生产验收
- main 与生产版本 0b850c4，含 3c74a96 父子单查询修复和新回归测试。独立源码检出通过采购、上游、订单应用集成测试。构建 fullstack 时沿用切换前生产二进制内的 user/admin 静态资源（467 个文件），保留线上入口。
- 服务 aishop-live，二进制 /usr/local/bin/aishop-atomic-0b850c4，systemd drop-in 99zzzzzz-procurement-atomic.conf。SHA-256 传输校验、源站首页及公网商品接口通过。生产只读确认采购 #76/#77 均 fulfilled，父子订单 delivered，各一条非空发码记录。未新建付费单。
- 回滚仅移除本次 drop-in，daemon-reload 后重启 aishop-live，返回 aishop-lifecycle-fix；无需数据库迁移。

### 2026-12-07 · 分站等改动发布预检
重建 /tmp/aishop-build 与现役 aishop-admin-reason 的 SHA-256 相同。核对生产已有 Go、Plus、七款商品定价触发器。用户及后台前端测试和构建通过。修正 CORS 测试签名、游客建单限流路由断言、分站 SSR 租户测试及采购错误的跨层引用，相关定向测试通过。全量发布仍受架构检查阻挡，未切换二进制或重跑定价 SQL，无生产回滚操作。

### 2026-12-07 · 分站账务与发布检查
支付回调的幂等、邮箱修正测试合并入 webhook 测试文件，保留所有测试函数及全局文件预算。职责断言对齐现役的回调引用绑定、原码复用、事务交付、分站通知与上游入口，并明确检查对应文件的函数。架构包及支付应用测试通过。发布前在候选检出运行全套验证。

生产验收：运行版本 ca0fb7a，Go 全库测试、vet、采购强制重跑、fullstack 嵌入资源测试、两个前端的测试和构建全部通过。增加可空的 procurement_orders.observed_progress。主站及分站共用服务 aishop-live 健康，公网财务页入口、工作台与财务页 JS 和本次构建逐字节一致，匿名财务请求返回业务 401。对 51 个活跃分站在生产库只读事务执行财务 handler，逐站逐币种对比独立流水加总，7 家有流水，净利润合计 268.88 CNY，待结算 265.88 CNY，差异 0。采购 239–241、对应本地订单和有效交付记录均正常。未使用分销商密码登录。回滚时移除 zzzz-reseller-ca0fb7a.conf 并 daemon-reload、重启 aishop-live，恢复原 aishop-admin-reason；可空进度列兼容原版本。

### 2026-12-09 · Claude Team 混合席位（本地）
快速购买按规格分别选数量，沿用多行订单报价和提交。此商品前后端按同商品数量合计校验起购，逐规格核库存。订单用例验证 1+0 拒绝、1+1、2+0、1+2 通过；用户端 85 项测试及构建通过。商品 50 仍待上架，未部署本地代码。回退范围为快速购买组件、buyNow store、checkout 和订单数量校验。

生产验收：混选变更 fb817fd，测试归属登记 808bfda，完整 Go 测试、采购回归及用户端测试和构建通过。按各 50 席上架商品 50，两规格 SKU 58/59，主站及现有 63 家活跃分站初始零售 308/1288，未写供货特价；保留网站汇率。现役原始二进制与 /tmp/aishop-build 重建 SHA256 一致，在该基线上只替换受影响的订单校验及用户端资源，保留管理后台。主站及 sealpilot.org 租户生产预览均验证 1 席被拒、1+1=1596、2+0=616、0+2=2576、1+2=2884，未创建支付。回退时先下架商品，移除 zzzzz-team-fb817fd.conf 后 daemon-reload 并重启 aishop-live。

### 2026-12-09 · Claude Team 结算右栏
数量为零时仍挂载 Team 结算面板，选择器移动到右栏表单顶部。四规格按价格排序，合计数量限制按商品配置，清零后保留选择器。用户前端测试及构建通过。基线已与线上 fb817fd 二进制重建核对。
