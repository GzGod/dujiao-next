<template>
  <section class="gupg">
    <div class="gupg__stepper">
      <div
        v-for="(label, idx) in stepLabels"
        :key="label"
        class="gupg__step"
        :class="{ 'is-done': idx < currentStep, 'is-active': idx === currentStep }"
      >
        <span class="gupg__dot">{{ idx < currentStep ? '✓' : idx + 1 }}</span>
        <span>{{ label }}</span>
      </div>
    </div>

    <div v-if="errorMsg" class="gupg__alert gupg__alert--err">{{ errorMsg }}</div>

    <!-- Step 1: Paste Session & Check (NO login required) -->
    <template v-if="!quoteResult && !orderState">
      <div class="gupg__field">
        <label class="gupg__label">
          <span>粘贴完整 GPT Session JSON（无需登录即可查价）</span>
          <a href="https://chatgpt.com/api/auth/session" target="_blank" rel="noopener noreferrer">获取 Session →</a>
        </label>
        <textarea
          v-model="sessionText"
          rows="4"
          class="gupg__textarea"
          placeholder='登录 ChatGPT 后访问 chatgpt.com/api/auth/session，全选复制完整 JSON 粘贴到此处'
          :disabled="checking"
        />
      </div>
      <button
        type="button"
        class="x-btn x-btn--primary gupg__full"
        :disabled="checking || !sessionText.trim()"
        @click="checkUpgrade"
      >
        {{ checking ? '正在实时核价（可能需要 15~60 秒）…' : '查询可升档位与实时价格' }}
      </button>
    </template>

    <!-- Step 2: Review, Select Plan & Payment Method (Alipay / USDT / Wallet) -->
    <template v-else-if="quoteResult && !orderState">
      <div class="gupg__account">
        <div>
          <div class="gupg__meta-lbl">当前账号</div>
          <strong>{{ quoteResult.email || '—' }}</strong>
        </div>
        <div style="text-align:right;">
          <div class="gupg__meta-lbl">当前套餐</div>
          <strong>{{ quoteResult.current_label || quoteResult.current_plan || '—' }}</strong>
        </div>
      </div>

      <div v-if="quoteResult.options?.length" class="gupg__options">
        <button
          v-for="opt in quoteResult.options"
          :key="opt.agent_quote_id"
          type="button"
          class="gupg__opt"
          :class="{ 'is-selected': selectedQuoteId === opt.agent_quote_id }"
          @click="selectedQuoteId = opt.agent_quote_id"
        >
          <div>
            <strong>升级至 {{ opt.target_label }}</strong>
            <div class="gupg__opt-sub">报价有效期至 {{ formatTime(opt.expires_at) }}</div>
          </div>
          <span class="gupg__opt-price">¥{{ opt.retail_price }}</span>
        </button>
      </div>
      <div v-else class="gupg__alert gupg__alert--err">
        {{ quoteResult.message || '当前账号暂无可升级档位，请检查订阅状态后重试。' }}
      </div>

      <div v-if="quoteResult.unavailable?.length" class="gupg__unavail">
        <div v-for="u in quoteResult.unavailable" :key="u.target">
          {{ u.target }}：{{ u.message }}
        </div>
      </div>

      <!-- Payment Method Selector: Alipay / USDT / Wallet -->
      <div v-if="selectedOption" class="gupg__pay-wrap">
        <div class="gupg__meta-lbl" style="margin-bottom:6px;">选择支付方式</div>
        <div class="gupg__channels">
          <button
            v-for="ch in paymentChannels"
            :key="ch.id"
            type="button"
            class="gupg__ch"
            :class="{ 'is-selected': !useBalance && selectedChannelId === ch.id }"
            @click="useBalance = false; selectedChannelId = ch.id"
          >
            {{ ch.name }}
          </button>
          <button
            v-if="userAuthStore.isAuthenticated"
            type="button"
            class="gupg__ch"
            :class="{ 'is-selected': useBalance }"
            @click="useBalance = true; selectedChannelId = 0"
          >
            站内钱包余额
          </button>
        </div>
      </div>

      <label v-if="selectedOption" class="gupg__consent">
        <input v-model="confirmed" type="checkbox" />
        <span>
          我已核对当前套餐（{{ quoteResult.current_label || quoteResult.current_plan }}）与目标档位（{{ selectedOption.target_label }}），
          同意支付 <strong>¥{{ selectedOption.retail_price }}</strong> 并自动提交升级办理。
        </span>
      </label>

      <div class="gupg__row">
        <button type="button" class="x-btn x-btn--ghost" :disabled="submitting" @click="resetQuote">重新查价</button>
        <button
          v-if="selectedOption"
          type="button"
          class="x-btn x-btn--primary"
          :disabled="submitting || !confirmed || (!useBalance && !selectedChannelId)"
          @click="submitUpgrade"
        >
          {{ submitting ? '正在创建支付…' : `立即支付 ¥${selectedOption.retail_price}` }}
        </button>
      </div>
    </template>

    <!-- Step 2.5: Inline QR / Cashier Payment -->
    <template v-else-if="orderState && orderState.progress_status === 'pending_pay'">
      <div class="gupg__account">
        <div>
          <div class="gupg__meta-lbl">升级单号</div>
          <strong class="gupg__mono">{{ orderState.order_no }}</strong>
        </div>
        <div style="text-align:right;">
          <div class="gupg__meta-lbl">应付金额</div>
          <strong style="color:#059669;">¥{{ orderState.retail_price }}</strong>
        </div>
      </div>

      <div class="gupg__qr-box">
        <img v-if="qrDataUrl" :src="qrDataUrl" alt="支付二维码" class="gupg__qr-img" />
        <a
          v-if="paymentInfo?.pay_url"
          :href="paymentInfo.pay_url"
          target="_blank"
          rel="noopener noreferrer"
          class="x-btn x-btn--primary gupg__full"
          style="margin-top:8px;"
        >
          打开收银台完成支付 →
        </a>
        <div class="gupg__qr-tip">
          <i class="gupg__pulse" />等待支付确认中，付款后将自动提交升级…
        </div>
      </div>

      <div class="gupg__row" style="margin-top:10px;">
        <button type="button" class="x-btn x-btn--ghost" @click="pollOrder">我已支付，刷新状态</button>
        <button type="button" class="x-btn x-btn--ghost" @click="resetAll">返回重选</button>
      </div>
    </template>

    <!-- Step 3: Live Progress / Pause / Supplement / Completed -->
    <template v-else-if="orderState">
      <div class="gupg__account">
        <div>
          <div class="gupg__meta-lbl">升级单号</div>
          <strong class="gupg__mono">{{ orderState.order_no }}</strong>
        </div>
        <div style="text-align:right;">
          <div class="gupg__meta-lbl">目标档位</div>
          <strong>{{ orderState.target_label }} · ¥{{ orderState.retail_price }}</strong>
        </div>
      </div>

      <div v-if="orderState.progress_status === 'completed'" class="gupg__alert gupg__alert--ok">
        <strong>升级已完成！</strong> 您的 {{ orderState.target_label }} 套餐已扣款生效，请刷新 ChatGPT 页面查看。
      </div>

      <div v-else-if="orderState.can_supplement" class="gupg__supplement">
        <div class="gupg__alert gupg__alert--warn">
          {{ orderState.failure_hint || '您的 Session 已失效，请在同一 GPT 账号下获取新 Session 并补交。' }}
        </div>
        <textarea
          v-model="supplementSession"
          rows="3"
          class="gupg__textarea"
          placeholder="粘贴同一原 GPT 账号的新完整 Session JSON"
          :disabled="busyAction"
        />
        <button
          type="button"
          class="x-btn x-btn--primary gupg__full"
          style="margin-top:8px;"
          :disabled="busyAction || !supplementSession.trim()"
          @click="submitSupplement"
        >
          {{ busyAction ? '补交中…' : '补交新 Session 继续办理' }}
        </button>
      </div>

      <div v-else-if="orderState.failure_hint || orderState.last_error" class="gupg__alert gupg__alert--warn">
        {{ orderState.failure_hint || orderState.last_error }}
      </div>

      <div v-else class="gupg__status">
        <span><i class="gupg__pulse" />{{ statusText }}</span>
        <button type="button" class="x-btn x-btn--ghost gupg__btn-sm" :disabled="busyAction" @click="pollOrder">刷新进度</button>
      </div>

      <div class="gupg__row" style="margin-top:12px;">
        <button
          v-if="orderState.can_pause"
          type="button"
          class="x-btn x-btn--ghost"
          :disabled="busyAction"
          @click="pauseOrder"
        >
          {{ busyAction ? '处理中…' : '付款前申请暂停' }}
        </button>
        <button
          v-if="orderState.progress_status === 'completed' || orderState.upstream_refunded || orderState.progress_status === 'failed'"
          type="button"
          class="x-btn x-btn--ghost"
          @click="resetAll"
        >
          再升一单
        </button>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import QRCode from 'qrcode'
import { userApi } from '../../api/client'
import { useUserAuthStore } from '../../stores/userAuth'

const userAuthStore = useUserAuthStore()
const stepLabels = ['查价', '确认付款', '自动办理', '完成']

const sessionText = ref('')
const checking = ref(false)
const submitting = ref(false)
const busyAction = ref(false)
const errorMsg = ref('')

const quoteResult = ref<any>(null)
const paymentChannels = ref<any[]>([])
const selectedQuoteId = ref('')
const selectedChannelId = ref<number>(0)
const useBalance = ref(false)
const confirmed = ref(false)

const orderState = ref<any>(null)
const accessToken = ref('')
const paymentInfo = ref<any>(null)
const qrDataUrl = ref('')
const supplementSession = ref('')

let pollTimer: ReturnType<typeof setInterval> | undefined

const selectedOption = computed(() =>
  (quoteResult.value?.options || []).find((o: any) => o.agent_quote_id === selectedQuoteId.value) || null
)

const currentStep = computed(() => {
  if (!quoteResult.value && !orderState.value) return 0
  if (!orderState.value || orderState.value.progress_status === 'pending_pay') return 1
  if (orderState.value.progress_status === 'completed' || orderState.value.upstream_refunded) return 3
  return 2
})

const statusText = computed(() => {
  const o = orderState.value
  if (!o) return ''
  if (o.pause_status === 'paused') return '已提交暂停，正在等待上游回收确认…'
  if (o.release_status === 'needs_review') return '订单审核核实中，请联系客服协助'
  return '正在自动办理升级（每 10 秒自动刷新进度）…'
})

function formatTime(iso: string) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

async function checkUpgrade() {
  if (checking.value || !sessionText.value.trim()) return
  checking.value = true
  errorMsg.value = ''
  try {
    const res = await userApi.post('/public/gpt-upgrade/check', { session: sessionText.value.trim() }, { timeout: 330000 })
    const data = res.data?.data || null
    quoteResult.value = data
    paymentChannels.value = data?.payment_channels || []
    selectedQuoteId.value = data?.options?.[0]?.agent_quote_id || ''
    selectedChannelId.value = paymentChannels.value[0]?.id || 0
    useBalance.value = false
    confirmed.value = false
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '查价失败，请确认 Session 有效后重试'
  } finally {
    checking.value = false
  }
}

async function submitUpgrade() {
  if (submitting.value || !selectedQuoteId.value || !confirmed.value) return
  submitting.value = true
  errorMsg.value = ''
  try {
    const res = await userApi.post('/public/gpt-upgrade/pay', {
      agent_quote_id: selectedQuoteId.value,
      confirmed: true,
      channel_id: useBalance.value ? 0 : selectedChannelId.value,
      use_balance: useBalance.value,
    })
    const data = res.data?.data || {}
    accessToken.value = data.access_token || ''
    orderState.value = data.order || null
    paymentInfo.value = data.payment || null
    qrDataUrl.value = ''
    if (!data.paid && data.payment?.qr_code) {
      try {
        qrDataUrl.value = await QRCode.toDataURL(data.payment.qr_code, { width: 210, margin: 1 })
      } catch {
        qrDataUrl.value = ''
      }
    }
    sessionText.value = ''
    startPolling(data.paid ? 10000 : 3000)
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '发起支付失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}

async function pollOrder() {
  if (!orderState.value?.order_no || !accessToken.value) return
  try {
    const res = await userApi.get(`/public/gpt-upgrade/orders/${encodeURIComponent(orderState.value.order_no)}`, {
      params: { token: accessToken.value },
    })
    const next = res.data?.data || orderState.value
    const wasPending = orderState.value.progress_status === 'pending_pay'
    orderState.value = next
    if (wasPending && next.progress_status !== 'pending_pay') {
      startPolling(10000)
    }
    if (next.progress_status === 'completed' || next.upstream_refunded) {
      stopPolling()
    }
  } catch {
    // keep polling
  }
}

async function pauseOrder() {
  if (busyAction.value || !orderState.value?.order_no || !accessToken.value) return
  busyAction.value = true
  errorMsg.value = ''
  try {
    const res = await userApi.post(
      `/public/gpt-upgrade/orders/${encodeURIComponent(orderState.value.order_no)}/pause`,
      {},
      { params: { token: accessToken.value } }
    )
    orderState.value = res.data?.data || orderState.value
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '暂停失败'
  } finally {
    busyAction.value = false
  }
}

async function submitSupplement() {
  if (busyAction.value || !orderState.value?.order_no || !supplementSession.value.trim()) return
  busyAction.value = true
  errorMsg.value = ''
  try {
    const res = await userApi.post(
      `/public/gpt-upgrade/orders/${encodeURIComponent(orderState.value.order_no)}/supplement`,
      { session: supplementSession.value.trim(), email: orderState.value.email || '' },
      { params: { token: accessToken.value } }
    )
    orderState.value = res.data?.data || orderState.value
    supplementSession.value = ''
    startPolling(10000)
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '补交失败，请确认是同一原 GPT 账号的 Session'
  } finally {
    busyAction.value = false
  }
}

function startPolling(ms: number) {
  stopPolling()
  pollTimer = setInterval(pollOrder, ms)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = undefined
  }
}

function resetQuote() {
  quoteResult.value = null
  selectedQuoteId.value = ''
  confirmed.value = false
  errorMsg.value = ''
}

function resetAll() {
  stopPolling()
  orderState.value = null
  accessToken.value = ''
  paymentInfo.value = null
  qrDataUrl.value = ''
  resetQuote()
}

onUnmounted(stopPolling)
</script>

<style scoped>
.gupg, .gupg * { box-sizing: border-box; }
.gupg { width: 100%; padding: 8px 24px 24px 16px; }
@media (max-width: 767px) { .gupg { padding: 4px 0 20px; } }
.gupg__stepper {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 11px 16px; margin-bottom: 18px; border-radius: 12px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  font-size: 12px; color: var(--x-ink-3, #6b7280);
}
.gupg__step { display: inline-flex; align-items: center; gap: 5px; font-weight: 500; white-space: nowrap; }
.gupg__dot {
  width: 17px; height: 17px; border-radius: 999px;
  background: rgba(127, 127, 127, 0.2);
  display: inline-flex; align-items: center; justify-content: center;
  font-size: 10px; font-weight: 700; flex-shrink: 0;
}
.gupg__step.is-active { color: var(--x-ink, #111827); font-weight: 700; }
.gupg__step.is-active .gupg__dot { background: var(--x-ink, #111827); color: var(--x-surface, #fff); }
.gupg__step.is-done { color: #059669; }
.gupg__step.is-done .gupg__dot { background: #10b981; color: #fff; }

.gupg__alert { padding: 10px 12px; border-radius: 10px; font-size: 12px; margin-bottom: 12px; line-height: 1.5; }
.gupg__alert--err { background: #fef2f2; color: #b91c1c; }
.gupg__alert--ok { background: #ecfdf5; border: 1px solid #a7f3d0; color: #065f46; }
.gupg__alert--warn { background: #fffbeb; border: 1px solid #fde68a; color: #92400e; }

.gupg__field { margin-bottom: 18px; }
.gupg__label { display: flex; justify-content: space-between; align-items: center; font-size: 12px; font-weight: 600; margin-bottom: 8px; }
.gupg__label a { color: #059669; text-decoration: none; }
.gupg__textarea {
  width: 100%; padding: 12px 14px; border-radius: 12px;
  border: 1px solid var(--x-line, #e5e7eb);
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.04));
  color: inherit; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; line-height: 1.5; resize: vertical;
}

.gupg__account {
  display: flex; justify-content: space-between; gap: 12px;
  padding: 11px 13px; border-radius: 12px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  border: 1px solid var(--x-line, #e5e7eb);
  font-size: 13px; margin-bottom: 12px;
}
.gupg__meta-lbl { font-size: 11px; color: var(--x-ink-3, #6b7280); margin-bottom: 2px; }
.gupg__mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }

.gupg__options { display: grid; gap: 8px; margin-bottom: 12px; }
.gupg__opt {
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
  padding: 12px 14px; border-radius: 12px; text-align: left; cursor: pointer;
  border: 1.5px solid var(--x-line, #e5e7eb); background: transparent; color: inherit;
}
.gupg__opt.is-selected { border-color: #10b981; background: rgba(16, 185, 129, 0.06); }
.gupg__opt-sub { font-size: 11px; color: var(--x-ink-3, #6b7280); margin-top: 2px; }
.gupg__opt-price { font-size: 18px; font-weight: 800; color: #059669; white-space: nowrap; }

.gupg__pay-wrap { margin-bottom: 12px; }
.gupg__channels { display: flex; flex-wrap: wrap; gap: 8px; }
.gupg__ch {
  padding: 8px 14px; border-radius: 10px; font-size: 12px; font-weight: 600; cursor: pointer;
  border: 1.5px solid var(--x-line, #e5e7eb); background: transparent; color: inherit;
}
.gupg__ch.is-selected { border-color: #10b981; background: rgba(16, 185, 129, 0.08); color: #059669; }

.gupg__qr-box {
  display: flex; flex-direction: column; align-items: center;
  padding: 16px; border-radius: 14px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  border: 1px solid var(--x-line, #e5e7eb);
}
.gupg__qr-img { width: 200px; height: 200px; border-radius: 10px; background: #fff; padding: 6px; }
.gupg__qr-tip { margin-top: 10px; font-size: 12px; color: var(--x-ink-3, #6b7280); }

.gupg__unavail { font-size: 11px; color: var(--x-ink-3, #6b7280); margin-bottom: 10px; display: grid; gap: 4px; }
.gupg__consent {
  display: flex; align-items: flex-start; gap: 8px;
  font-size: 12px; line-height: 1.5; margin-bottom: 12px; cursor: pointer;
}
.gupg__consent input { margin-top: 3px; }

.gupg__status {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  padding: 11px 13px; border-radius: 12px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  font-size: 12px;
}
.gupg__pulse {
  display: inline-block; width: 7px; height: 7px; border-radius: 50%;
  background: #10b981; margin-right: 6px; animation: gupg-pulse 1.4s infinite;
}
@keyframes gupg-pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.35; } }

.gupg__row { display: flex; gap: 8px; }
.gupg__row > button { flex: 1; }
.gupg__full { width: 100%; }
.gupg__btn-sm { padding: 6px 10px; font-size: 12px; }
</style>
