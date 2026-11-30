<template>
  <section v-if="eligible" class="xck__card" style="margin-bottom:16px;padding:20px;border:1px solid var(--x-line);border-radius:16px;">
    <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:12px;">
      <div>
        <strong style="font-size:15px;">OpenAI 美国实体卡短信接码</strong>
        <p style="margin:4px 0 0;font-size:12px;color:var(--x-ink-3,#6b7280);">
          单次有效 20 分钟；未收到短信满 90 秒可免费换号（最多 2 次），仍未收到可一键退回站内钱包余额。
        </p>
      </div>
      <span v-if="state?.attempts_used" style="font-size:12px;color:var(--x-ink-3,#6b7280);white-space:nowrap;">
        已取号 {{ state.attempts_used }} / {{ state.max_attempts }}
      </span>
    </div>

    <div v-if="errorMsg" style="margin-bottom:12px;padding:10px 12px;border-radius:10px;background:#fef2f2;color:#b91c1c;font-size:12px;">
      {{ errorMsg }}
    </div>
    <div v-if="refunded" style="padding:12px;border-radius:10px;background:#ecfdf5;color:#047857;font-size:13px;font-weight:600;">
      订单金额已自动退回您的站内钱包余额，请前往个人中心查看。
    </div>

    <template v-else-if="!activation">
      <button type="button" class="x-btn x-btn--primary" :disabled="busy" @click="requestNumber">
        {{ busy ? '正在分配美国实体号…' : '开始获取手机号' }}
      </button>
    </template>

    <template v-else>
      <div style="display:grid;gap:12px;margin-bottom:14px;">
        <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 14px;border-radius:12px;background:var(--x-surface-soft,rgba(127,127,127,0.06));border:1px solid var(--x-line);">
          <div>
            <div style="font-size:11px;color:var(--x-ink-3,#6b7280);">美国手机号（点击右侧复制）</div>
            <div style="font-family:ui-monospace,monospace;font-size:18px;font-weight:700;margin-top:2px;">+{{ activation.phone_number }}</div>
          </div>
          <button type="button" class="x-btn x-btn--ghost" @click="copyVal(activation.phone_number, 'phone')">
            {{ copied === 'phone' ? '已复制' : '复制号码' }}
          </button>
        </div>

        <div v-if="activation.status === 'received' && activation.sms_code" style="display:flex;align-items:center;justify-content:space-between;gap:12px;padding:14px;border-radius:12px;background:#ecfdf5;border:1px solid #a7f3d0;color:#065f46;">
          <div>
            <div style="font-size:11px;">已收到 OpenAI 短信验证码</div>
            <div style="font-family:ui-monospace,monospace;font-size:24px;font-weight:800;letter-spacing:2px;margin-top:2px;">{{ activation.sms_code }}</div>
          </div>
          <button type="button" class="x-btn x-btn--primary" @click="copyVal(activation.sms_code, 'code')">
            {{ copied === 'code' ? '已复制' : '复制验证码' }}
          </button>
        </div>

        <div v-else-if="activation.status === 'waiting'" style="display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 14px;border-radius:12px;background:var(--x-surface-soft,rgba(127,127,127,0.06));font-size:13px;">
          <span>正在自动监听短信验证码（每 5 秒刷新）…</span>
          <strong style="font-family:ui-monospace,monospace;">剩余 {{ countdownText }}</strong>
        </div>
      </div>

      <div v-if="activation.status !== 'received'" style="display:flex;flex-wrap:wrap;gap:10px;">
        <button type="button" class="x-btn x-btn--ghost" :disabled="busy" @click="loadState">手动刷新验证码</button>
        <button
          v-if="state?.can_replace || (state?.cooldown_left && state.attempts_used < state.max_attempts)"
          type="button"
          class="x-btn x-btn--ghost"
          :disabled="busy || !state?.can_replace"
          @click="requestNumber"
        >
          {{ state?.can_replace ? `免费换号（剩余 ${state.max_attempts - state.attempts_used} 次）` : `换号冷却中 (${state?.cooldown_left || 0}s)` }}
        </button>
        <button
          v-if="state?.can_refund"
          type="button"
          class="x-btn x-btn--primary"
          :disabled="busy"
          @click="refundOrder"
        >
          {{ busy ? '处理中…' : '未收到码，退回钱包余额' }}
        </button>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { userApi } from '../../api/client'

const props = defineProps<{ order: any }>()

const state = ref<any>(null)
const busy = ref(false)
const errorMsg = ref('')
const refunded = ref(false)
const copied = ref('')
const nowMs = ref(Date.now())
let pollTimer: ReturnType<typeof setInterval> | undefined
let tickTimer: ReturnType<typeof setInterval> | undefined

const eligible = computed(() => {
  const o = props.order
  if (!o || !o.paid_at || o.status === 'canceled' || o.status === 'refunded') return false
  const items = [
    ...(o.items || []),
    ...((o.children || []).flatMap((c: any) => c.items || [])),
  ]
  return items.some((it: any) => {
    const title = typeof it?.title === 'object' ? JSON.stringify(it.title) : String(it?.title || '')
    return title.includes('接码') || title.toLowerCase().includes('sms')
  })
})

const activation = computed(() => state.value?.activation || null)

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
    setTimeout(() => { if (copied.value === key) copied.value = '' }, 2000)
  } catch {}
}

async function loadState() {
  if (!eligible.value) return
  try {
    const res = await userApi.get(`/orders/${props.order.order_no}/sms`)
    state.value = res.data?.data || null
    errorMsg.value = ''
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || e?.message || ''
  }
}

async function requestNumber() {
  if (busy.value) return
  busy.value = true
  errorMsg.value = ''
  try {
    const res = await userApi.post(`/orders/${props.order.order_no}/sms/request`, {})
    state.value = res.data?.data || null
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || e?.message || '取号失败，请稍后重试'
  } finally {
    busy.value = false
  }
}

async function refundOrder() {
  if (busy.value) return
  busy.value = true
  errorMsg.value = ''
  try {
    await userApi.post(`/orders/${props.order.order_no}/sms/refund`, {})
    refunded.value = true
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || e?.message || '退款失败，请联系客服'
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  if (!eligible.value) return
  void loadState()
  pollTimer = setInterval(() => {
    if (activation.value?.status === 'waiting') void loadState()
  }, 5000)
  tickTimer = setInterval(() => { nowMs.value = Date.now() }, 1000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
  if (tickTimer) clearInterval(tickTimer)
})
</script>
