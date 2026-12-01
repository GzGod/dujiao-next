# 生产环境上线交接文档（2026-12-02）

## 1. 当前线上版本与服务状态

- **服务器**：`root@166.88.97.164`
- **主服务**：`aishop-live.service`（监听 `127.0.0.1:18320`）
- **当前生效二进制**：`/usr/local/bin/aishop-redeem-ux`
- **当前最高 systemd drop-in**：`/etc/systemd/system/aishop-live.service.d/91-redeem-ux.conf`
- **最新 Git Commit**：`ddcb632`（`origin/main`）
- **验证结果**：`systemctl is-active aishop-live` → `active`，`http://127.0.0.1:18320/` → `HTTP 200`

---

## 2. 本次上线内容汇总

### 2.1 核销站交互全面改版（`91-redeem-ux.conf`）
- **涉及文件**：`frontend/user/src/views/Redemption.vue`
- **改动要点**：
  1. URL 参数 `?code=XGAI-...` 自动回填并触发校验。
  2. 智能分流：`unused` / `inactive` / `needs_info`（`can_submit === true`）直接进入第 2 步；`processing` / `completed` / `needs_action` / `destroyed` 直接展示实时进度卡，不再误报错误。
  3. 第 2 步新增小白友好 3 步 Session 获取引导 + 粘贴后实时邮箱识别提示。
  4. 顶部新增 4 步进度条（输入核销码 → 获取 Session → 核对确认 → 自动完成）。
  5. 提交后停留在原地实时进度卡，支持每 10 秒自动轮询、手动刷新、`needs_info` 一键重新提交、完成后展示成功卡片。

### 2.2 GM Pay 内嵌收银台网络选择与官方链 Logo（`90-gm-chains.conf`）
- **涉及文件**：
  - `frontend/user/src/components/GmInlineCashier.vue`
  - `frontend/user/public/images/payments/chains/*`（`base.png`, `bsc.png`, `ethereum.png`, `tron.png`, `polygon.png`, `arbitrum.png`, `optimism.png`, `solana.png`, `monad.jpg`, `hyperevm.jpg`, `plasma.jpg`）
- **改动要点**：
  - 居中突出展示 2 列付款网络卡片网格，替换为各链官方本地 Logo。
  - **注意**：当前 `aishop-pay`（`http://127.0.0.1:18321/payments/gmpay/v1/config`）返回 7 条链（`base`, `monad`, `hyperevm`, `arbitrum`, `ethereum`, `binance`, `plasma`），尚未返回 `tron`；一旦 `aishop-pay` 配置下发 `tron`，前端会自动展示 `tron.png`。

### 2.3 GPTGET 代理对账账本（管理后台）
- **涉及文件**：
  - `internal/bootstrap/gptupgrade/handler.go`（新增 3 个只读管理端代理接口）
  - `frontend/admin/src/views/admin/UpstreamReconciliation.vue`
- **改动要点**：
  - 管理后台「日常运营」侧边栏新增上游对账账本入口，支持查询余额、对账流水与汇总。

### 2.4 分站审批通过自动发邮件
- **涉及文件**：
  - `internal/app/jobs/consumer/reseller_approval.go`
  - `internal/queue/reseller_approval.go`
  - `internal/app/container/services_foundation.go`
  - `internal/modules/reseller/application/management.go`
- **说明**：已随本次二进制编译上线，通过线上 Resend SMTP（`noreply@xuegaogx.cc`）自动发送审批通过通知。

---

## 3. 回滚方式

如需回滚至上一版本，删除对应 drop-in 并重启服务即可：

```bash
ssh root@166.88.97.164 'rm -f /etc/systemd/system/aishop-live.service.d/91-redeem-ux.conf && systemctl daemon-reload && systemctl restart aishop-live'
```

---

## 4. 待确认 / 后续事项

- [x] 已给目前「已审批通过但无 active 域名」的 15 位分站长批量补发建站提醒邮件（2026-12-02 01:55，全部发送成功 15/15）。
- [ ] 将本地未提交的 `reseller_approval.go` 等文件整理后提交至 `origin/main`。
