# 生产环境上线交接文档（2026-12-02 独立核销站 redeem.xuegaogx.cc 交互改版）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **服务**：`aishop-redeem.service`（独立 Node.js 服务，目录 `/opt/aishop-redeem`，域名 `https://redeem.xuegaogx.cc`）
- **备份文件**：
  - `/opt/aishop-redeem/app.js.bak-20261202`
  - `/opt/aishop-redeem/style.css.bak-20261202`
- **验证结果**：`systemctl is-active aishop-redeem` → `active`，`https://redeem.xuegaogx.cc/` → `HTTP 200`

---

## 2. 本次上线内容

之前改版仅覆盖了主站内嵌的 `xuegaogx.cc/redeem`，本次将独立核销站 `https://redeem.xuegaogx.cc`（`/opt/aishop-redeem/app.js` + `style.css`）同步升级为完整新版体验：

1. **URL `?code=XGAI-...` 自动回填并校验**。
2. **智能分流**：未使用/待补交直接进第 2 步；已提交/办理中/已完成/需处理/已销毁自动直达第 4 步实时进度卡，不再弹报错。
3. **第 2 步小白 3 步 Session 引导**：`① 登录 ChatGPT ↗ → ② 打开 session 接口 ↗ → ③ Ctrl+A 复制回来点「一键粘贴」` + 实时账号邮箱识别。
4. **顶部 4 步进度条**：`输入核销码 → 获取 Session → 核对确认 → 实时进度`。
5. **提交后原地停留实时进度卡**：不再踢回第 1 步，带脉冲状态、每 10 秒自动轮询、手动刷新、`needs_info` 一键重提、完成后绿色成功卡。
6. 完整保留分站白标（`applySite()`）、深浅色主题切换、`/progress`、`/records`、`/tutorial`。

---

## 3. 回滚方式

```bash
ssh root@166.88.97.164 'cp -a /opt/aishop-redeem/app.js.bak-20261202 /opt/aishop-redeem/app.js && cp -a /opt/aishop-redeem/style.css.bak-20261202 /opt/aishop-redeem/style.css && systemctl restart aishop-redeem'
```
