<template>
  <section v-if="eligible" class="hsms" :class="{ 'hsms--compact': compact }">
    <div v-if="!compact" class="hsms__head">
      <div>
        <strong class="hsms__title">OpenAI 美国实体卡短信接码</strong>
        <p class="hsms__sub">
          单次有效 20 分钟；未收到短信满 90 秒可免费换号（最多 2 次），仍未收到可一键退回站内钱包余额。
        </p>
      </div>
      <span v-if="state?.attempts_used" class="hsms__meta">
        第 {{ state.attempts_used }} / {{ state.max_attempts }} 次取号
      </span>
    </div>

    <div class="hsms__stepper">
      <div
        v-for="(label, idx) in stepLabels"
        :key="label"
        class="hsms__step"
        :class="{ 'is-done': idx < currentStep, 'is-active': idx === currentStep }"
      >
        <span class="hsms__step-dot">{{ idx < currentStep ? '✓' : idx + 1 }}</span>
        <span>{{ label }}</span>
      </div>
    </div>

    <div v-if="errorMsg" class="hsms__alert hsms__alert--error">{{ errorMsg }}</div>

    <div v-if="refunded" class="hsms__refunded">
      <strong>订单金额已退回站内钱包余额</strong>
      <span>请前往个人中心查看余额明细</span>
    </div>

    <template v-else-if="!activation">
      <div class="hsms__ready-tip">
        <strong>付款成功！</strong> 20 分钟倒计时尚未开始，请在 OpenAI 准备好输入手机号时点击下方按钮。
      </div>
      <button type="button" class="x-btn x-btn--primary hsms__btn-full" :disabled="busy" @click="requestNumber">
        {{ busy ? '正在分配美国实体号…' : '开始获取美国实体手机号' }}
      </button>
    </template>

    <template v-else>
      <div v-if="compact && state?.attempts_used" class="hsms__compact-meta">
        <span>美国物理实体卡</span>
        <span>第 {{ state.attempts_used }} / {{ state.max_attempts }} 次取号</span>
      </div>

      <div class="hsms__box">
        <div>
          <div class="hsms__label">美国手机号（点击右侧复制）</div>
          <div class="hsms__phone">+{{ activation.phone_number }}</div>
        </div>
        <button type="button" class="x-btn x-btn--ghost hsms__btn-sm" @click="copyVal(activation.phone_number, 'phone')">
          {{ copied === 'phone' ? '已复制' : '复制号码' }}
        </button>
      </div>

      <div v-if="activation.status === 'received' && activation.sms_code" class="hsms__box hsms__box--code">
        <div>
          <div class="hsms__label">已收到 OpenAI 短信验证码</div>
          <div class="hsms__code">{{ activation.sms_code }}</div>
        </div>
        <button type="button" class="x-btn x-btn--primary hsms__btn-sm" @click="copyVal(activation.sms_code, 'code')">
          {{ copied === 'code' ? '已复制' : '复制验证码' }}
        </button>
      </div>

      <div v-else-if="activation.status === 'waiting'" class="hsms__status">
        <span><i class="hsms__pulse" />自动监听短信中（每 5 秒刷新）</span>
        <strong class="hsms__timer">{{ countdownText }}</strong>
      </div>

      <div v-else-if="state?.can_refund" class="hsms__alert hsms__alert--error">
        未收到短信验证码，点击下方按钮立即全额退回站内钱包余额。
      </div>

      <div v-if="activation.status !== 'received'" class="hsms__actions">
        <button type="button" class="x-btn x-btn--ghost" :disabled="busy" @click="loadState">手动刷新</button>
        <button
          v-if="state?.can_replace || (state?.cooldown_left && state.attempts_used < state.max_attempts)"
          type="button"
          class="x-btn x-btn--ghost"
          :disabled="busy || !state?.can_replace"
          @click="requestNumber"
        >
          {{ state?.can_replace ? `免费换号 (${state.max_attempts - state.attempts_used})` : `换号冷却 ${state?.cooldown_left || 0}s` }}
        </button>
      </div>

      <button
        v-if="activation.status !== 'received' && state?.can_refund"
        type="button"
        class="x-btn x-btn--primary hsms__btn-full"
        style="margin-top:10px;"
        :disabled="busy"
        @click="refundOrder"
      >
        {{ busy ? '处理中…' : '一键退回钱包余额' }}
      </button>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { userApi } from '../../api/client'

const props = defineProps<{ order: any; compact?: boolean }>()

const state = ref<any>(null)
const busy = ref(false)
const errorMsg = ref('')
const refunded = ref(false)
const copied = ref('')
const nowMs = ref(Date.now())
let pollTimer: ReturnType<typeof setInterval> | undefined
let tickTimer: ReturnType<typeof setInterval> | undefined

const stepLabels = ['付款', '取号', '接码', '完成']

const eligible = computed(() => {
  const o = props.order
  if (!o) return false
  if (o.status === 'canceled' || o.status === 'refunded') return false
  if (!props.compact && !o.paid_at) return false
  const items = [
    ...(o.items || []),
    ...((o.children || []).flatMap((c: any) => c.items || [])),
  ]
  return items.some((it: any) => {
    const title = typeof it?.title === 'object' ? JSON.stringify(it.title) : String(it?.title || it?.product_title || '')
    return title.includes('接码') || title.toLowerCase().includes('sms')
  })
})

const activation = computed(() => state.value?.activation || null)

const currentStep = computed(() => {
  if (refunded.value) return 3
  if (!activation.value) return 1
  if (activation.value.status === 'received' || state.value?.can_refund) return 3
  return 2
})

const countdownText = computed(() => {
  if (!activation.value?.expires_at) return '--:--'
  const diff = Math.max(0, Math.floor((Date.parse(activation.value.expires_at) - nowMs.value) / 1000))
  const m = String(Math.floor(diff / 60)).padStart(2, '0')
  const s = String(diff % 60).padStart(2, '0')
  return `${m}:${s}`
})

async function copyVal(text: string, key: string) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = key
    setTimeout(() => {
      if (copied.value === key) copied.value = ''
    }, 1500)
  } catch {
    // ignore clipboard errors
  }
}

async function loadState() {
  if (!props.order?.order_no || !eligible.value) return
  try {
    const res = await userApi.get(`/orders/${encodeURIComponent(props.order.order_no)}/sms`)
    state.value = res.data?.data || null
    errorMsg.value = ''
  } catch (e: any) {
    if (e?.response?.data?.msg) errorMsg.value = e.response.data.msg
  }
}

async function requestNumber() {
  if (!props.order?.order_no || busy.value) return
  busy.value = true
  errorMsg.value = ''
  try {
    const res = await userApi.post(`/orders/${encodeURIComponent(props.order.order_no)}/sms/request`)
    state.value = res.data?.data || null
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '获取手机号失败，请稍后重试'
  } finally {
    busy.value = false
  }
}

async function refundOrder() {
  if (!props.order?.order_no || busy.value) return
  busy.value = true
  errorMsg.value = ''
  try {
    await userApi.post(`/orders/${encodeURIComponent(props.order.order_no)}/sms/refund`)
    refunded.value = true
    await loadState()
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '退款失败，请联系客服'
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  loadState()
  pollTimer = setInterval(() => {
    if (activation.value?.status === 'waiting') {
      loadState()
    }
  }, 5000)
  tickTimer = setInterval(() => {
    nowMs.value = Date.now()
    if (state.value?.cooldown_left > 0) {
      state.value.cooldown_left = Math.max(0, state.value.cooldown_left - 1)
      if (state.value.cooldown_left === 0 && state.value.attempts_used < state.value.max_attempts) {
        state.value.can_replace = true
      }
    }
  }, 1000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
  if (tickTimer) clearInterval(tickTimer)
})
</script>

<style scoped>
.hsms {
  width: 100%;
  text-align: left;
  padding: 18px;
  margin-bottom: 16px;
  border: 1px solid var(--x-line, #e5e7eb);
  border-radius: 16px;
  background: var(--x-surface, #fff);
}
.hsms--compact {
  padding: 0;
  margin: 8px 0 0;
  border: 0;
  background: transparent;
}
.hsms__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.hsms__title { font-size: 15px; }
.hsms__sub { margin: 4px 0 0; font-size: 12px; color: var(--x-ink-3, #6b7280); }
.hsms__meta { font-size: 12px; color: var(--x-ink-3, #6b7280); white-space: nowrap; }

.hsms__stepper {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 4px;
  padding: 10px 12px;
  margin-bottom: 14px;
  border-radius: 12px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  font-size: 11px;
  color: var(--x-ink-3, #6b7280);
}
.hsms__step { display: flex; align-items: center; gap: 5px; font-weight: 500; }
.hsms__step-dot {
  width: 17px;
  height: 17px;
  border-radius: 999px;
  background: rgba(127, 127, 127, 0.2);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  font-weight: 700;
  flex-shrink: 0;
}
.hsms__step.is-active { color: var(--x-ink, #111827); font-weight: 700; }
.hsms__step.is-active .hsms__step-dot { background: var(--x-ink, #111827); color: var(--x-surface, #fff); }
.hsms__step.is-done { color: #059669; }
.hsms__step.is-done .hsms__step-dot { background: #10b981; color: #fff; }

.hsms__compact-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--x-ink-3, #6b7280);
  margin-bottom: 8px;
}
.hsms__ready-tip {
  padding: 11px 13px;
  border-radius: 12px;
  background: #ecfdf5;
  border: 1px solid #a7f3d0;
  color: #065f46;
  font-size: 12px;
  line-height: 1.5;
  margin-bottom: 12px;
}
.hsms__alert--error {
  margin-bottom: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: #fef2f2;
  color: #b91c1c;
  font-size: 12px;
}
.hsms__refunded {
  padding: 14px;
  border-radius: 12px;
  background: #ecfdf5;
  border: 1px solid #a7f3d0;
  color: #065f46;
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 13px;
}
.hsms__refunded span { font-size: 12px; opacity: 0.85; }
.hsms__box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  border-radius: 12px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  border: 1px solid var(--x-line, #e5e7eb);
  margin-bottom: 10px;
}
.hsms__box--code {
  background: #ecfdf5;
  border-color: #a7f3d0;
  color: #065f46;
}
.hsms__label { font-size: 11px; color: var(--x-ink-3, #6b7280); }
.hsms__box--code .hsms__label { color: #065f46; }
.hsms__phone { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 18px; font-weight: 700; margin-top: 2px; }
.hsms__code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 24px; font-weight: 800; letter-spacing: 2px; margin-top: 2px; }
.hsms__status {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--x-surface-soft, rgba(127, 127, 127, 0.06));
  font-size: 12px;
  margin-bottom: 12px;
}
.hsms__pulse {
  display: inline-block;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #10b981;
  margin-right: 6px;
  animation: hsms-pulse 1.4s infinite;
}
@keyframes hsms-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.35; }
}
.hsms__timer { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
.hsms__actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.hsms__btn-full { width: 100%; }
.hsms__btn-sm { padding: 7px 12px; font-size: 12px; }
</style>
