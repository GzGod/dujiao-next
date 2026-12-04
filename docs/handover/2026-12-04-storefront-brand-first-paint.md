# 分站首屏品牌

本地修改 frontend/user/src/App.vue、stores/app.ts（位于 frontend/user/src 下）和 frontend/user/index.html。模板缓存仅用于选择模板；配置返回前不挂载站点外壳，标签页使用空图标。配置失败保留无品牌重试入口。成功后沿用已有租户品牌与未配置时的默认策略。

前台 85 项测试通过，vue-tsc 与 Vite 构建通过。Chrome 本地加载构建产物，延迟返回 LinAI 公共配置，分别验证首次访问和缓存 xgai 模板的再次访问：首屏无导航品牌图，配置返回后导航首图为 LinAI 上传的 Logo，全程未请求雪糕横版 Logo 或默认 favicon.svg。未部署。

生产发布：7f97e27 已推送并部署到 aishop-live。独立源码构建通过 85 项测试，生产进程及健康检查通过。Chrome 访问三个公网域名，各测试首次打开及刷新，并延迟配置响应。LinAI 的首个导航 Logo 为上传的分站图片；主站和未配置 Logo 的 scalpelaido.store 按已有规则显示默认 Logo。三站均未在配置就绪前请求主站横版 Logo 或默认 favicon.svg。
