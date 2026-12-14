# 分站退款冲销修正 2026-12-15

398af27 已部署 aishop-live。无已入账利润或原流水已取消时跳过扣减。按整单有效利润（含提现拆分）计算退款冲销上限，排除已取消流水。
生产订单 5946 已全退，未记利润。事务校验订单和余额后将误扣流水 46 从 available 改为 canceled，保留原金额及备注。账户 8 可用、锁定、负余额均为 0，净利润和待结算各 33.09 元。未再次退款。全库无有效孤立退款扣减。
按上次生产源码和前端构建，未混入工作区 Gemini 或 Creem 变更。重建基线与旧二进制哈希不同，旧包含 macOS ._ 元数据。核对全部重建静态文件内容均存在于旧包，基线 Go 文本符号及大小一致。分站、订单、支付 52 包通过。主站和受影响分站公开配置 HTTP 200，未做真实支付退款。
回滚时移出 /etc/systemd/system/aishop-live.service.d/zzzzzzzzzzzz-refund-398af27.conf 后 daemon-reload 并重启 aishop-live，旧版本 aishop-payment-22d889b。账务更正独立保留。
