<template>
  <main class="redeem-page" :class="[theme.redemption_style==='simple'?'is-simple':'', stage !== 'verify' ? 'is-active' : '']" :style="{'--redeem-accent': theme.primary_color || '#0071e3'}">
    <header>
      <span class="redeem-eyebrow">{{ copy.title }}</span>
      <h1>{{ theme.redemption_title || copy.title }}</h1>
      <p>{{ theme.redemption_intro || copy.intro }}</p>
    </header>

    <section class="redeem-panel">
      <!-- Visual 4-Step Progress Bar -->
      <div class="redeem-stepper">
        <div
          v-for="(lbl, idx) in stepLabels"
          :key="lbl"
          class="redeem-step"
          :class="{ 'is-done': idx < currentStepIndex, 'is-active': idx === currentStepIndex }"
        >
          <span class="redeem-step__dot">{{ idx < currentStepIndex ? '✓' : idx + 1 }}</span>
          <span>{{ lbl }}</span>
        </div>
      </div>

      <!-- STAGE 1: Enter Code -->
      <template v-if="stage === 'verify'">
        <label class="redeem-field">
          <span>{{ copy.code }}</span>
          <input
            v-model="code"
            autocomplete="off"
            maxlength="80"
            :placeholder="flow.codePlaceholder"
            :disabled="busy"
            @keydown.enter="verify"
          />
        </label>
        <div class="redeem-actions">
          <button type="button" :disabled="busy || !code.trim()" @click="verify">
            {{ busy ? flow.checking : flow.startOrCheck }}
          </button>
          <button type="button" class="secondary" :disabled="busy || !code.trim()" @click="checkProgressOnly">
            {{ copy.progress }}
          </button>
        </div>
      </template>

      <!-- STAGE 2: Paste Session with Beginner-Friendly 3-Step Guide -->
      <template v-else-if="stage === 'session'">
        <div class="redeem-code-pill">
          <span>{{ copy.code }}：<code>{{ code }}</code></span>
          <button type="button" class="link-btn" @click="reset">{{ flow.changeCode }}</button>
        </div>

        <div class="session-guide-card">
          <div class="session-guide-head">
            <strong>{{ flow.guideTitle }}</strong>
            <a href="https://chatgpt.com/api/auth/session" target="_blank" rel="noopener noreferrer" class="session-open-btn">
              {{ flow.obtain }} ↗
            </a>
          </div>
          <ol class="session-steps">
            <li>{{ flow.step1 }}</li>
            <li>{{ flow.step2 }}</li>
            <li>{{ flow.step3 }}</li>
          </ol>
        </div>

        <div class="session-label">
          <label for="redemption-session">{{ copy.session }}</label>
          <button type="button" class="secondary small" :disabled="busy" @click="paste">{{ flow.paste }}</button>
        </div>
        <textarea
          id="redemption-session"
          v-model="session"
          rows="4"
          autocomplete="off"
          spellcheck="false"
          :placeholder="flow.sessionPlaceholder"
          :disabled="busy"
          @input="message = ''"
        />

        <div v-if="email" class="account-detected">
          <span>✓ {{ copy.account }}</span>
          <strong>{{ email }}</strong>
        </div>

        <div class="redeem-actions">
          <button type="button" class="secondary" @click="reset">{{ flow.back }}</button>
          <button type="button" :disabled="busy || !session.trim()" @click="check">{{ flow.check }}</button>
        </div>
      </template>

      <!-- STAGE 3: Review & Confirm -->
      <template v-else-if="stage === 'review'">
        <dl class="review-box">
          <div><dt>{{ copy.code }}</dt><dd><code>{{ code }}</code></dd></div>
          <div><dt>{{ copy.account }}</dt><dd><strong>{{ email }}</strong></dd></div>
        </dl>

        <label class="redeem-consent">
          <input v-model="consent" type="checkbox" />
          <span>{{ copy.consent }}</span>
        </label>
        <label v-if="verified?.status === 'needs_info'" class="redeem-consent">
          <input v-model="crossDevice" type="checkbox" />
          <span>{{ flow.crossDevice }}</span>
        </label>

        <div class="redeem-actions">
          <button type="button" class="secondary" :disabled="busy" @click="stage = 'session'; consent = false">{{ flow.back }}</button>
          <button type="button" :disabled="busy || !consent || !email" @click="submit">
            {{ busy ? flow.submitting : copy.submit }}
          </button>
        </div>
      </template>

      <!-- STAGE 4: Live Auto-Polling Progress Card (Never kicks user back!) -->
      <template v-else-if="stage === 'progress'">
        <div class="redeem-code-pill">
          <span>{{ copy.code }}：<code>{{ code }}</code></span>
          <button type="button" class="link-btn" @click="reset">{{ flow.redeemAnother }}</button>
        </div>

        <div class="status-card" :class="`is-${progressStatus || 'processing'}`">
          <div class="status-card__head">
            <span v-if="progressStatus === 'completed'" class="status-icon status-icon--ok">✓</span>
            <span v-else-if="progressStatus === 'destroyed' || progressStatus === 'needs_action' || progressStatus === 'needs_info'" class="status-icon status-icon--warn">!</span>
            <span v-else class="status-pulse" />
            <div>
              <strong>{{ statusHeadline }}</strong>
              <p>{{ statusSubline }}</p>
            </div>
          </div>
          <div v-if="lastCheckedText" class="status-card__meta">
            {{ flow.lastChecked }}：{{ lastCheckedText }}
          </div>
        </div>

        <div class="redeem-actions">
          <button
            v-if="progressStatus === 'needs_info' || (progressStatus === 'needs_action' && progressCanSubmit)"
            type="button"
            @click="reopenForSupplement"
          >
            {{ flow.resubmitSession }}
          </button>
          <button
            v-else-if="progressStatus !== 'completed' && progressStatus !== 'destroyed'"
            type="button"
            class="secondary"
            :disabled="busy"
            @click="pollProgress(true)"
          >
            {{ busy ? flow.checking : flow.refreshNow }}
          </button>
          <button type="button" class="secondary" @click="reset">
            {{ flow.redeemAnother }}
          </button>
        </div>
      </template>

      <p v-if="message" class="redeem-message" role="status" aria-live="polite">
        {{ message }}
        <a v-if="support" :href="support" target="_blank" rel="noopener noreferrer">{{ copy.support }} ↗</a>
      </p>
      <a v-if="support" class="support-link" :href="support" target="_blank" rel="noopener noreferrer">{{ copy.support }} ↗</a>
    </section>

    <aside v-if="stage === 'verify'">
      <h2>{{ copy.help }}</h2>
      <p>{{ copy.instructions }}</p>
    </aside>
  </main>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'

const store = useAppStore()
const route = useRoute()
const { locale } = useI18n()
const theme = computed(() => store.config?.reseller_theme || {})

const resources = {
  'zh-CN': {
    title: '兑换核销',
    intro: '输入核销码自动识别状态：未核销引导提交，已提交自动实时追踪充值进度。',
    code: '核销码',
    verify: '验证核销码',
    progress: '仅查进度',
    session: '账号 Session JSON',
    account: '本次办理账号',
    consent: '我确认拥有该账号，并同意仅将本次资料用于办理所购服务。',
    submit: '确认账号并提交充值',
    help: '办理说明',
    instructions: '请先在浏览器登录需要充值的 ChatGPT 官方账号，按页面提示获取完整 Session JSON 后提交。提交后页面会自动每 10 秒刷新进度，无需重复提交。',
    support: '联系客服',
    invalid: '核销码或 Session 格式不正确，请检查是否完整复制',
    pending: '资料已提交，系统正在自动充值中（每 10 秒自动刷新进度）',
    unknown: '暂无法确认状态，请稍后刷新进度或联系客服',
    unavailable: '当前核销码不可提交，已为您切换至进度查看',
    states: {
      unused: '未使用（可立即提交核销）',
      inactive: '可办理',
      processing: '系统正在自动充值办理中',
      completed: '充值已完成！请刷新 ChatGPT 页面核对权益',
      needs_info: 'Session 已失效，请重新获取并补交同账号 Session',
      needs_action: '需要人工协助处理，请联系客服',
      destroyed: '该核销码已作废或销毁',
    },
  },
  'zh-TW': {
    title: '兌換核銷',
    intro: '輸入核銷碼自動辨識狀態：未核銷引導提交，已提交自動即時追蹤儲值進度。',
    code: '核銷碼',
    verify: '驗證核銷碼',
    progress: '僅查進度',
    session: '帳號 Session JSON',
    account: '本次辦理帳號',
    consent: '我確認擁有該帳號，並同意僅將本次資料用於辦理所購服務。',
    submit: '確認帳號並提交儲值',
    help: '辦理說明',
    instructions: '請先在瀏覽器登入需要儲值的 ChatGPT 官方帳號，依頁面提示取得完整 Session JSON 後提交。提交後頁面會自動每 10 秒重新整理進度，勿重複提交。',
    support: '聯絡客服',
    invalid: '核銷碼或 Session 格式不正確，請檢查是否完整複製',
    pending: '資料已提交，系統正在自動儲值中（每 10 秒自動更新進度）',
    unknown: '暫無法確認狀態，請稍後重新整理進度或聯絡客服',
    unavailable: '目前核銷碼不可提交，已為您切換至進度檢視',
    states: {
      unused: '未使用（可立即提交核銷）',
      inactive: '可辦理',
      processing: '系統正在自動儲值辦理中',
      completed: '儲值已完成！請重新整理 ChatGPT 頁面核對權益',
      needs_info: 'Session 已失效，請重新取得並補交同帳號 Session',
      needs_action: '需要人工協助處理，請聯絡客服',
      destroyed: '該核銷碼已作廢或銷毀',
    },
  },
  'en-US': {
    title: 'Redeem your code',
    intro: 'Enter your code to start redemption or automatically track live activation progress.',
    code: 'Redemption code',
    verify: 'Verify code',
    progress: 'Check progress',
    session: 'Account Session JSON',
    account: 'Account to process',
    consent: 'I own this account and consent to using these details only to process this purchased service.',
    submit: 'Confirm & Submit',
    help: 'Instructions',
    instructions: 'Sign in to your ChatGPT account in this browser, copy the complete Session JSON, and submit. Progress auto-refreshes every 10s after submission.',
    support: 'Contact support',
    invalid: 'Invalid code or Session JSON format',
    pending: 'Submitted! Auto-processing your order (auto-refreshes every 10s)',
    unknown: 'Unable to confirm status. Please refresh or contact support.',
    unavailable: 'This code is already in progress or finished.',
    states: {
      unused: 'Unused (ready to redeem)',
      inactive: 'Available',
      processing: 'Processing your order automatically',
      completed: 'Completed! Refresh ChatGPT to verify your plan.',
      needs_info: 'Session expired — please submit a fresh Session for the same account.',
      needs_action: 'Action required — please contact support.',
      destroyed: 'This code has been voided.',
    },
  },
}

const flowResources = {
  'zh-CN': {
    steps: ['输入核销码', '获取 Session', '核对确认', '自动完成'],
    codePlaceholder: '粘贴您的核销码（如 XGAI-XXXX-...）',
    startOrCheck: '下一步 / 查询状态',
    checking: '查询中…',
    submitting: '提交中…',
    changeCode: '更换核销码',
    guideTitle: '3 步获取 Session（30 秒完成）',
    obtain: '打开获取 Session',
    step1: '先在当前浏览器登录需要充值的 ChatGPT 账号',
    step2: '点击右上角「打开获取 Session ↗」按钮',
    step3: '在新页面按 Ctrl+A（Mac 按 ⌘+A）全选复制，回来点下方「一键粘贴」',
    paste: '一键粘贴',
    sessionPlaceholder: '粘贴从 chatgpt.com/api/auth/session 复制的完整 JSON',
    back: '上一步',
    check: '检测账号并继续',
    expired: 'Session 已过期或有效期不足，请重新打开链接刷新复制。',
    clipboard: '无法读取剪贴板，请手动在输入框中粘贴。',
    crossDevice: '换了设备或清过缓存，使用原账号跨设备补交',
    lastChecked: '上次同步',
    refreshNow: '立即刷新进度',
    resubmitSession: '重新补交同账号 Session',
    redeemAnother: '核销其他码',
    processingSub: '页面每 10 秒自动同步最新进度，您可以放心等待，无需重复提交。',
    completedSub: '权益已生效，请前往 ChatGPT 刷新页面确认。',
  },
  'zh-TW': {
    steps: ['輸入核銷碼', '取得 Session', '核對確認', '自動完成'],
    codePlaceholder: '貼上您的核銷碼（如 XGAI-XXXX-...）',
    startOrCheck: '下一步 / 查詢狀態',
    checking: '查詢中…',
    submitting: '提交中…',
    changeCode: '更換核銷碼',
    guideTitle: '3 步取得 Session（30 秒完成）',
    obtain: '開啟取得 Session',
    step1: '先在目前瀏覽器登入需要儲值的 ChatGPT 帳號',
    step2: '點擊右上角「開啟取得 Session ↗」按鈕',
    step3: '在新頁面按 Ctrl+A（Mac 按 ⌘+A）全選複製，回來點下方「一鍵貼上」',
    paste: '一鍵貼上',
    sessionPlaceholder: '貼上從 chatgpt.com/api/auth/session 複製的完整 JSON',
    back: '上一步',
    check: '檢測帳號並繼續',
    expired: 'Session 已過期或有效期不足，請重新開啟連結重新整理複製。',
    clipboard: '無法讀取剪貼簿，請手動在輸入框中貼上。',
    crossDevice: '換了裝置或清除過快取，使用原帳號跨裝置補交',
    lastChecked: '上次同步',
    refreshNow: '立即重新整理進度',
    resubmitSession: '重新補交同帳號 Session',
    redeemAnother: '核銷其他碼',
    processingSub: '頁面每 10 秒自動同步最新進度，無需重複提交。',
    completedSub: '權益已生效，請前往 ChatGPT 重新整理頁面確認。',
  },
  'en-US': {
    steps: ['Code', 'Session', 'Confirm', 'Status'],
    codePlaceholder: 'Paste your code (e.g. XGAI-XXXX-...)',
    startOrCheck: 'Continue / Check Status',
    checking: 'Checking…',
    submitting: 'Submitting…',
    changeCode: 'Change code',
    guideTitle: '3 Quick Steps to Get Session',
    obtain: 'Open Session Page',
    step1: 'Sign in to the target ChatGPT account in this browser',
    step2: 'Click "Open Session Page ↗" on the right',
    step3: 'Press Ctrl+A / ⌘+A to copy all text, then click "Paste" below',
    paste: 'Paste',
    sessionPlaceholder: 'Paste the complete JSON from chatgpt.com/api/auth/session',
    back: 'Back',
    check: 'Check Account & Continue',
    expired: 'Session expired. Please reopen the link and copy a fresh one.',
    clipboard: 'Clipboard unavailable. Please paste manually.',
    crossDevice: 'Switched device or cleared cache (resubmit same account)',
    lastChecked: 'Last synced',
    refreshNow: 'Refresh Now',
    resubmitSession: 'Resubmit Fresh Session',
    redeemAnother: 'Redeem Another Code',
    processingSub: 'Auto-refreshing every 10s. Please wait—do not resubmit.',
    completedSub: 'All done! Refresh ChatGPT to see your updated plan.',
  },
}

const copy = computed(() => resources[locale.value as keyof typeof resources] || resources['en-US'])
const flow = computed(() => flowResources[locale.value as keyof typeof flowResources] || flowResources['en-US'])
const stepLabels = computed(() => flow.value.steps)
const support = computed(() => {
  const value = String(store.config?.contact?.telegram || '')
  return /^https:\/\/(t\.me|telegram\.me)\/[A-Za-z0-9_]+$/.test(value) ? value : ''
})

const stage = ref<'verify' | 'session' | 'review' | 'progress'>('verify')
const code = ref('')
const session = ref('')
const consent = ref(false)
const crossDevice = ref(false)
const busy = ref(false)
const message = ref('')
const verified = ref<any>(null)
const progressStatus = ref('')
const progressActionMessage = ref('')
const progressCanSubmit = ref(false)
const lastCheckedText = ref('')

let controller: AbortController | undefined
let pollTimer: ReturnType<typeof setInterval> | undefined

const currentStepIndex = computed(() => {
  if (stage.value === 'verify') return 0
  if (stage.value === 'session') return 1
  if (stage.value === 'review') return 2
  return progressStatus.value === 'completed' ? 4 : 3
})

const email = computed(() => {
  try {
    const value = JSON.parse(session.value)?.user?.email
    return typeof value === 'string' ? value : ''
  } catch {
    return ''
  }
})

const statusHeadline = computed(() => {
  const map = copy.value.states as Record<string, string>
  return map[progressStatus.value] || copy.value.states.processing
})

const statusSubline = computed(() => {
  if (progressActionMessage.value) return progressActionMessage.value
  if (progressStatus.value === 'completed') return flow.value.completedSub
  if (progressStatus.value === 'processing' || !progressStatus.value) return flow.value.processingSub
  return copy.value.instructions
})

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = undefined
  }
}

function startPolling() {
  stopPolling()
  pollTimer = setInterval(() => {
    if (stage.value === 'progress' && !['completed', 'destroyed'].includes(progressStatus.value)) {
      pollProgress(false)
    } else {
      stopPolling()
    }
  }, 10000)
}

function reset() {
  stopPolling()
  stage.value = 'verify'
  verified.value = null
  session.value = ''
  consent.value = false
  crossDevice.value = false
  message.value = ''
  progressStatus.value = ''
  progressActionMessage.value = ''
  progressCanSubmit.value = false
  lastCheckedText.value = ''
}

function validateSession() {
  if (new TextEncoder().encode(session.value).length > 524288) {
    throw Error(copy.value.invalid)
  }
  let parsed
  try {
    parsed = JSON.parse(session.value)
  } catch {
    throw Error(copy.value.invalid)
  }
  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed) && 'marketingEligibility' in parsed) {
    delete parsed.marketingEligibility
    session.value = JSON.stringify(parsed)
  }
  if (
    !parsed ||
    new TextEncoder().encode(session.value).length > 131072 ||
    typeof parsed.accessToken !== 'string' ||
    parsed.accessToken.length < 20 ||
    typeof parsed.user?.email !== 'string' ||
    !parsed.user.email.includes('@')
  ) {
    throw Error(copy.value.invalid)
  }
  if (parsed.expires !== undefined && (!Number.isFinite(Date.parse(parsed.expires)) || Date.parse(parsed.expires) <= Date.now() + 60000)) {
    throw Error(flow.value.expired)
  }
  return parsed
}

function check() {
  message.value = ''
  try {
    validateSession()
    stage.value = 'review'
    consent.value = false
  } catch (e: any) {
    message.value = e.message || copy.value.invalid
  }
}

async function paste() {
  try {
    session.value = await navigator.clipboard.readText()
    message.value = ''
    try {
      validateSession()
    } catch {
      // let user see pasted text & error on next click
    }
  } catch {
    message.value = flow.value.clipboard
  }
}

async function request(operation: string, payload: object) {
  controller = new AbortController()
  const timer = setTimeout(() => controller?.abort(), 30000)
  try {
    const response = await fetch('/api/v1/public/redemptions/' + operation, {
      method: 'POST',
      credentials: 'same-origin',
      redirect: 'error',
      referrerPolicy: 'no-referrer',
      cache: 'no-store',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
      signal: controller.signal,
    })
    const result = await response.json()
    if (!response.ok || result.status_code !== 0) throw Error(result.msg || copy.value.unknown)
    return result.data
  } finally {
    clearTimeout(timer)
  }
}

async function run(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  message.value = ''
  try {
    code.value = code.value.trim().toUpperCase()
    if (!/^[A-Z0-9-]{24,80}$/.test(code.value)) throw Error(copy.value.invalid)
    await action()
  } catch (e: any) {
    message.value = e.message || copy.value.unknown
  } finally {
    busy.value = false
  }
}

// Smart verify: unused/needs_info -> Step 2; processing/completed -> Live Progress Card directly!
function verify() {
  return run(async () => {
    verified.value = null
    session.value = ''
    consent.value = false
    crossDevice.value = false
    const data = await request('verify', { code: code.value })
    if (data.can_submit === true && ['unused', 'inactive', 'needs_info', 'needs_action'].includes(data.status) && Number.isInteger(data.version) && data.version >= 1 && data.destroyed !== true) {
      verified.value = data
      stage.value = 'session'
      return
    }
    // Already submitted / processing / completed -> show live progress card instead of throwing an error!
    progressStatus.value = data.status || 'processing'
    progressActionMessage.value = typeof data.action_message === 'string' ? data.action_message.trim() : ''
    progressCanSubmit.value = data.can_submit === true
    lastCheckedText.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
    stage.value = 'progress'
    if (!['completed', 'destroyed'].includes(progressStatus.value)) startPolling()
  })
}

function checkProgressOnly() {
  return run(async () => {
    const data = await request('progress', { code: code.value })
    progressStatus.value = data.status || 'processing'
    progressActionMessage.value = typeof data.action_message === 'string' ? data.action_message.trim() : ''
    progressCanSubmit.value = data.can_submit === true
    lastCheckedText.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
    stage.value = 'progress'
    if (!['completed', 'destroyed'].includes(progressStatus.value)) startPolling()
  })
}

async function pollProgress(showBusy: boolean) {
  if (!code.value) return
  if (showBusy) busy.value = true
  try {
    const data = await request('progress', { code: code.value })
    progressStatus.value = data.status || progressStatus.value
    progressActionMessage.value = typeof data.action_message === 'string' ? data.action_message.trim() : ''
    progressCanSubmit.value = data.can_submit === true
    lastCheckedText.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
    if (['completed', 'destroyed'].includes(progressStatus.value)) stopPolling()
  } catch {
    // keep polling quietly
  } finally {
    if (showBusy) busy.value = false
  }
}

function reopenForSupplement() {
  stopPolling()
  verify()
}

function submit() {
  return run(async () => {
    if (!verified.value || !consent.value) throw Error(copy.value.invalid)
    const parsed = validateSession()
    const payload: Record<string, unknown> = {
      code: code.value,
      version: verified.value.version,
      session: session.value,
      email: parsed.user.email,
      consent: true,
    }
    if (crossDevice.value) payload.cross_device = true
    try {
      const data = await request('submit', payload)
      if (data?.submitted === true) {
        progressStatus.value = 'processing'
        lastCheckedText.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
        stage.value = 'progress'
        startPolling()
      } else {
        message.value = copy.value.unknown
      }
    } finally {
      session.value = ''
      consent.value = false
      crossDevice.value = false
      verified.value = null
    }
  })
}

onMounted(() => {
  const qCode = typeof route.query.code === 'string' ? route.query.code.trim() : ''
  if (qCode) {
    code.value = qCode
    verify()
  }
})

onBeforeUnmount(() => {
  stopPolling()
  controller?.abort()
  session.value = ''
})
</script>

<style scoped>
.redeem-page { max-width: 760px; margin: 32px auto; padding: 24px; color: var(--ui-text-primary); }
.redeem-page.is-active { margin: 16px auto; }
header { margin-bottom: 24px; }
.redeem-eyebrow { font-size: 12px; color: var(--redeem-accent); font-weight: 600; }
h1 { font-size: 30px; font-weight: 700; letter-spacing: -.035em; margin: 6px 0; }
header p { color: var(--ui-text-muted); line-height: 1.7; margin: 8px 0 0; font-size: 14px; }
.is-active header { margin-bottom: 18px; }
.is-active header h1 { font-size: 24px; }
.is-active header p { display: none; }

.redeem-panel, aside {
  padding: 26px;
  border: 1px solid var(--ui-border-strong);
  border-radius: 22px;
  background: linear-gradient(150deg, color-mix(in srgb, var(--ui-bg-elevated) 94%, transparent), color-mix(in srgb, var(--ui-bg-page) 86%, transparent));
  box-shadow: inset 0 1px 0 #ffffff26, 0 4px 16px #00000008;
  backdrop-filter: blur(22px);
}
.is-simple .redeem-panel { box-shadow: none; border-radius: 12px; }
aside { margin-top: 20px; }
aside h2 { font-size: 15px; margin: 0 0 8px; }
aside p { font-size: 13px; color: var(--ui-text-muted); line-height: 1.7; margin: 0; }

/* 4-step visual stepper */
.redeem-stepper {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 10px 14px; margin-bottom: 20px; border-radius: 14px;
  background: var(--ui-bg-soft); font-size: 12px; color: var(--ui-text-muted);
}
.redeem-step { display: inline-flex; align-items: center; gap: 6px; font-weight: 500; white-space: nowrap; }
.redeem-step__dot {
  width: 19px; height: 19px; border-radius: 999px;
  background: rgba(127, 127, 127, 0.2);
  display: inline-flex; align-items: center; justify-content: center;
  font-size: 10px; font-weight: 700; flex-shrink: 0;
}
.redeem-step.is-active { color: var(--ui-text-primary); font-weight: 700; }
.redeem-step.is-active .redeem-step__dot { background: var(--redeem-accent); color: #fff; }
.redeem-step.is-done { color: #059669; }
.redeem-step.is-done .redeem-step__dot { background: #10b981; color: #fff; }

.redeem-code-pill {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  padding: 10px 14px; margin-bottom: 16px; border-radius: 12px;
  background: var(--ui-bg-page); border: 1px solid var(--ui-border); font-size: 12.5px;
}
.redeem-code-pill code { font-family: ui-monospace, monospace; font-weight: 700; }
.link-btn { border: 0; background: transparent; color: var(--redeem-accent); font-size: 12px; font-weight: 600; cursor: pointer; padding: 0; min-height: auto; box-shadow: none; }

.redeem-field { display: block; margin-bottom: 16px; font-size: 13px; font-weight: 600; }
input:not([type=checkbox]), textarea {
  display: block; width: 100%; padding: 12px 14px; margin-top: 8px;
  border: 1px solid var(--ui-border-strong); border-radius: 12px;
  background: var(--ui-bg-page); color: inherit; font-size: 13.5px;
}
textarea { height: 108px; min-height: 108px; max-height: 240px; resize: vertical; font: 12px/1.6 ui-monospace, monospace; }
input:focus, textarea:focus { outline: 2px solid var(--redeem-accent); outline-offset: 2px; }

.session-guide-card {
  padding: 14px 16px; margin-bottom: 16px; border-radius: 14px;
  background: var(--ui-accent-soft); border: 1px solid var(--ui-border);
}
.session-guide-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 8px; font-size: 13px; }
.session-open-btn {
  padding: 6px 12px; border-radius: 999px; background: var(--redeem-accent); color: #fff !important;
  font-size: 12px; font-weight: 600; text-decoration: none; white-space: nowrap;
}
.session-steps { margin: 0; padding-left: 18px; font-size: 12px; line-height: 1.7; color: var(--ui-text-muted); }

.session-label { display: flex; align-items: center; justify-content: space-between; gap: 12px; font-size: 13px; font-weight: 600; }
.account-detected {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  margin-top: 12px; padding: 10px 14px; border-radius: 12px;
  background: rgba(16, 185, 129, 0.12); border: 1px solid rgba(16, 185, 129, 0.3);
  color: #059669; font-size: 13px;
}

.review-box { padding: 16px; border-radius: 14px; background: var(--ui-bg-page); border: 1px solid var(--ui-border); margin: 0 0 16px; display: grid; gap: 10px; font-size: 13px; }
.review-box dt { font-size: 11px; color: var(--ui-text-muted); margin-bottom: 2px; }
.review-box dd { margin: 0; overflow-wrap: anywhere; }

.redeem-consent { display: flex; gap: 10px; align-items: flex-start; font-size: 13px; margin-bottom: 12px; cursor: pointer; }
.redeem-consent input { margin-top: 3px; }

/* Live Progress Card */
.status-card {
  padding: 18px; border-radius: 16px; margin-bottom: 16px;
  border: 1px solid var(--ui-border); background: var(--ui-bg-page);
}
.status-card.is-completed { background: rgba(16, 185, 129, 0.1); border-color: rgba(16, 185, 129, 0.35); }
.status-card.is-needs_info, .status-card.is-needs_action, .status-card.is-destroyed {
  background: rgba(245, 158, 11, 0.1); border-color: rgba(245, 158, 11, 0.35);
}
.status-card__head { display: flex; align-items: flex-start; gap: 12px; }
.status-card__head strong { display: block; font-size: 15px; margin-bottom: 4px; }
.status-card__head p { margin: 0; font-size: 12.5px; color: var(--ui-text-muted); line-height: 1.6; }
.status-card__meta { margin-top: 12px; padding-top: 10px; border-top: 1px solid var(--ui-border); font-size: 11px; color: var(--ui-text-muted); }

.status-icon {
  width: 28px; height: 28px; border-radius: 999px; flex-shrink: 0;
  display: inline-flex; align-items: center; justify-content: center; font-weight: 800; font-size: 14px;
}
.status-icon--ok { background: #10b981; color: #fff; }
.status-icon--warn { background: #f59e0b; color: #fff; }
.status-pulse {
  width: 12px; height: 12px; margin: 6px 4px 0; border-radius: 50%; flex-shrink: 0;
  background: var(--redeem-accent); box-shadow: 0 0 0 4px color-mix(in srgb, var(--redeem-accent) 25%, transparent);
  animation: r-pulse 1.4s infinite;
}
@keyframes r-pulse { 0%, 100% { opacity: 1; transform: scale(1); } 50% { opacity: 0.45; transform: scale(0.85); } }

button {
  padding: 11px 20px; border-radius: 999px; min-height: 44px;
  background: var(--redeem-accent); color: #fff; font-weight: 600; font-size: 13.5px;
  border: 0; cursor: pointer;
}
button:disabled { opacity: .5; cursor: not-allowed; }
.secondary { background: var(--ui-bg-soft); color: var(--ui-text-primary); border: 1px solid var(--ui-border-strong); }
.small { padding: 6px 12px; min-height: 32px; font-size: 12px; }
.redeem-actions { display: flex; gap: 10px; margin-top: 16px; flex-wrap: wrap; }
.redeem-actions button:first-child { flex: 1; }
.redeem-message { margin-top: 14px; padding: 12px; background: var(--ui-accent-soft); border: 1px solid var(--ui-border); border-radius: 12px; font-size: 13px; }
.support-link { display: block; text-align: center; font-size: 12px; margin-top: 16px; color: var(--redeem-accent); }

@media (max-width: 600px) {
  .redeem-page { padding: 16px; margin: 12px auto; }
  .redeem-panel, aside { padding: 20px; }
  .redeem-stepper { font-size: 11px; padding: 8px 10px; }
}
</style>
