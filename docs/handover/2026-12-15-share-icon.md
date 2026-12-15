# 分站分享图标 2026-12-15

115935d 已部署 aishop-live，基线与 398af27 二进制完全一致。SSR 通过分站主域和 /uploads/reseller/ 下的 site_icon 或 site_logo 输出 og:image、twitter:image、favicon、Apple 图标。无图分站图标请求返回 404，主站保持原状。
web、storefrontseo、httpserver 测试通过。Twitterbot 标识公网检查 naiwa-ai.shop 和 xuegaoai.fyi 各自图片返回 200，主站 favicon 200。未实发 X 私信，旧卡片可能被缓存。
