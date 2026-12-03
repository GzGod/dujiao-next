分站域名开通（生产）

本次上线 scripts/reseller-origin/provision.py 到 /usr/local/lib/aishop-domain-origin/provision.py，default-tls.conf 到 /etc/nginx/sites-enabled/00-aishop-default-tls。HTTP 默认站已返回 404。TLS 默认站拒绝未匹配的 SNI。安装前检查是否已有 443 default_server，nginx -t 后 reload。

已审批分站由应用轮询 A、TXT 后入队。签证书前 worker 独立检查 TXT、A 和 AAAA。reload 后循环校验证书、健康响应和商城响应头，成功生成 ready 标记。现有应用巡检读取 ready 并启用域名。失败退避上限调整至 15 分钟。线上验证现有主站、中转站和 hydroai.shop 首页均为 200，未绑定 Host 的 HTTP 为 404，未知 SNI 的 TLS 握手失败。此次未创建新的生产分站。
