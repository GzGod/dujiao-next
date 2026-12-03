# 支付回调流水号绑定

状态：本地修复、测试通过，待发布。未变更生产配置或数据，无数据库迁移。

XorPay 和 EPUSDT 的创建结果与回调分别使用相同的 AOID 和 TradeID。普通订单和钱包充值在入账事务内重新读取并锁定支付记录。已绑定非空流水号与本次非空流水号不符时返回 ErrPaymentInvalid，记录 payment_callback_provider_ref_conflict，保留已有值。空值允许首次补录，同号重复通知走锁内幂等分支。原本可绕开事务更新元信息的重复回调也统一走锁内判断。

本地验证：go test -count=1 ./internal/modules/payment/... 通过。新增双请求冲突的集成用例单独连续运行三次通过。覆盖并发首次绑定仅一个成功，以及获胜流水号再次通知。并发用例使用 SQLite 单连接，未在生产 PostgreSQL 或真实网关发送回调。无需历史数据回填。

排查冲突时根据日志中的 payment_id 和 channel_id 对照网关账单，再决定是否人工处理。

## 补充优化（2026-12-03 21:25 · 未推生产）
- `internal/modules/payment/application/payment_service_callback.go`：
  1. `validateCallbackPaymentFacts` 比对 `payment.ProviderRef` 与 `input.ProviderRef` 前先做 `strings.TrimSpace`，避免首尾空格误判冲突；
  2. `payment_callback_provider_ref_conflict` 告警日志补充 `provider_type` 与截断脱敏后的 `stored_ref`、`incoming_ref`（前 6 + 后 4 位），便于线上直接排查网关流水冲突。
- 状态：仅本地代码优化，未推生产（本机未安装 Go，后续发版前在构建机运行 `go test -count=1 ./internal/modules/payment/...` 回归验证）。

## 复核后修复（本地待发布）

XorPay 和 EPUSDT 在普通支付与钱包充值中共用流水号写入规则。首次绑定会去除首尾空白。已绑定时保留原值，纯空白输入不写入。不同非空值仍由事务校验拒绝。其他渠道保留原有写入策略。

回调入口、流水冲突及异常日志使用统一脱敏方法。长度不超过 10 的非空流水号显示为 ***，长流水号展示前 6 后 4 个字符。补测首次绑定、重复、纯空格、冲突以及脱敏长度边界。使用本机临时 Go 工具链运行 go test -count=1 ./internal/logger ./internal/modules/payment/... 全部通过。未推送或部署。

## 生产发布

支付修复 f4d7fb4 已推送并部署到 aishop-live。发布从独立源码快照构建，沿用生产前端资源。支付模块与日志包测试通过，生产二进制 SHA-256 核验、进程版本、首页资源和商品接口健康检查通过。本次未发起真实支付。
