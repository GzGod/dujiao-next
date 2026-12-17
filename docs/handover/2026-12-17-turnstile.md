## 2026-12-17 MAX.AI 下单验证
card.gyznai.cn 已加入 Cloudflare AIshop checkout 5 和生产 PAYMENT_TURNSTILE_WIDGETS，重启 aishop-live。主站、该站、yhpai.cn 验证接口均正常。新域名仍需两端同步。

## 自动同步 cd3ac75
aishop-turnstile-sync.timer 每轮结束约 60 秒后检查 active + verified 域名及 active 分站，每批最多 10 个。仅补本地映射缺失，远端单独删除需核对。首组主站不修改，其他组满后尝试创建 managed 组件。额度或权限不足时保留验证拦截，下轮重试。
服务器 /usr/local/lib/aishop-turnstile-sync/sync.py 使用 /root/aishop-turnstile-sync.env 中限定本账户的 Turnstile 编辑令牌。不得提交密钥。确认远端写入后原子更新商城配置，重启 aishop-live 并探测，失败回滚。停用同步用 systemctl disable --now aishop-turnstile-sync.timer。
两端 8 项测试通过。正式读取 5 组，45 个启用域名均覆盖，MAX.AI 内存模拟缺失后恢复并实测本地接口。无新域名，PUT/POST 和回滚只用模拟测试。查看 journalctl -u aishop-turnstile-sync.service。
