<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import QRCode from 'qrcode'
import { walletAPI } from '../api'

const props = withDefaults(defineProps<{
  orderTotal: number
  walletBalance: number
  isAuthenticated: boolean
  alipayChannelId: number
  currency?: string
  chunkLimit?: number
}>(), {
  currency: 'CNY',
  chunkLimit: 1000,
})

const emit = defineEmits<{
  (event: 'login'): void
  (event: 'balance-updated', newBalance?: number): void
}>()

const expanded = ref(false)
const creating = ref(false)
const errorMsg = ref('')
const successMsg = ref('')
const activeRechargeNo = ref('')
const activeAmount = ref(0)
const qrDataUrl = ref('')
const payUrl = ref('')
let pollTimer: ReturnType<typeof setInterval> | null = null

const shouldShow = computed(() => props.orderTotal > props.chunkLimit && props.alipayChannelId > 0)
const shortfall = computed(() => Math.max(0, Number((props.orderTotal - props.walletBalance).toFixed(2))))
const nextChunk = computed(() => {
  if (shortfall.value <= 0) return 0
  return Math.min(props.chunkLimit, shortfall.value)
})
const remainingChunks = computed(() => {
  if (shortfall.value <= 0) return 0
  return Math.ceil(shortfall.value / props.chunkLimit)
})

const stopPolling = () => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

const resetPayment = () => {
  stopPolling()
  activeRechargeNo.value = ''
  activeAmount.value = 0
  qrDataUrl.value = ''
  payUrl.value = ''
}

const startChunkRecharge = async () => {
  if (creating.value || nextChunk.value <= 0) return
  creating.value = true
  errorMsg.value = ''
  successMsg.value = ''
  resetPayment()

  const amt = nextChunk.value
  try {
    const res = await walletAPI.recharge({
      amount: amt.toFixed(2),
      channel_id: props.alipayChannelId,
    })
    const data = res.data?.data as {
      recharge_no?: string
      qr_code?: string
      pay_url?: string
    } | undefined
    const rno = String(data?.recharge_no || '')
    const qr = String(data?.qr_code || '')
    const url = String(data?.pay_url || '')
    if (!rno || (!qr && !url)) {
      throw new Error('创建支付宝充值单失败，请稍后重试')
    }
    activeRechargeNo.value = rno
    activeAmount.value = amt
    payUrl.value = url
    const qrContent = qr || url
    if (qrContent.startsWith('data:image/')) {
      qrDataUrl.value = qrContent
    } else {
      qrDataUrl.value = await QRCode.toDataURL(qrContent, { width: 196, margin: 1 })
    }

    pollTimer = setInterval(async () => {
      if (!activeRechargeNo.value) {
        stopPolling()
        return
      }
      try {
        const detailRes = await walletAPI.rechargeDetail(activeRechargeNo.value)
        const status = String((detailRes.data?.data as { status?: string } | undefined)?.status || '').toLowerCase()
        if (status === 'paid' || status === 'success' || status === 'completed') {
          stopPolling()
          successMsg.value = `✓ 本笔 ¥${amt.toFixed(2)} 已到账！`
          resetPayment()
          emit('balance-updated')
        } else if (status === 'expired' || status === 'failed' || status === 'canceled') {
          stopPolling()
          errorMsg.value = '该笔充值已失效，请重新发起'
          resetPayment()
        }
      } catch {
        // ignore transient poll error
      }
    }, 3000)
  } catch (err: any) {
    errorMsg.value = err?.response?.data?.msg || err?.message || '发起充值失败，请重试'
  } finally {
    creating.value = false
  }
}

onBeforeUnmount(stopPolling)
</script>

<template>
  <div v-if="shouldShow" class="sar-card">
    <button type="button" class="sar-head" @click="expanded = !expanded">
      <div class="sar-head-left">
        <span class="sar-badge">大额防风控</span>
        <span class="sar-title">支付宝付不了 ¥{{ orderTotal.toFixed(0) }}？点此分笔充余额（每笔 ≤ ¥{{ chunkLimit }}）</span>
      </div>
      <span class="sar-chevron">{{ expanded ? '收起 ▲' : '展开 ▼' }}</span>
    </button>

    <div v-if="expanded" class="sar-body">
      <template v-if="!isAuthenticated">
        <p class="sar-tip">
          支付宝单笔大额易触发风控拦截。登录后可按每笔 <b>¥{{ chunkLimit }}</b> 分次充进站内钱包，余额够了直接一次性下单。
        </p>
        <button type="button" class="sar-btn-primary" @click="emit('login')">
          登录账号并分笔充值 →
        </button>
      </template>

      <template v-else-if="shortfall <= 0">
        <div class="sar-ok">
          ✓ 当前钱包余额 <b>¥{{ walletBalance.toFixed(2) }}</b> 已足够支付本单，勾选上方「使用钱包余额」即可直接下单！
        </div>
      </template>

      <template v-else>
        <div class="sar-stats">
          <span>当前余额：<b>¥{{ walletBalance.toFixed(2) }}</b></span>
          <span>还差：<b>¥{{ shortfall.toFixed(2) }}</b>（约 {{ remainingChunks }} 笔）</span>
        </div>

        <div v-if="successMsg" class="sar-ok">{{ successMsg }}</div>
        <div v-if="errorMsg" class="sar-err">{{ errorMsg }}</div>

        <div v-if="activeRechargeNo && qrDataUrl" class="sar-qr-box">
          <img :src="qrDataUrl" alt="支付宝充值二维码" class="sar-qr-img" />
          <div class="sar-qr-info">
            <div class="sar-qr-amt">请用支付宝扫码支付 <b>¥{{ activeAmount.toFixed(2) }}</b></div>
            <div class="sar-qr-sub">付款后 3 秒内自动到账并刷新余额，请勿关闭窗口</div>
            <div class="sar-qr-actions">
              <a v-if="payUrl" :href="payUrl" target="_blank" rel="noopener noreferrer" class="sar-link-btn">打开支付宝 ↗</a>
              <button type="button" class="sar-cancel-btn" @click="resetPayment">取消本笔</button>
            </div>
          </div>
        </div>

        <button
          v-else
          type="button"
          class="sar-btn-primary"
          :disabled="creating"
          @click="startChunkRecharge"
        >
          {{ creating ? '正在生成支付宝二维码…' : `支付宝充值本笔 ¥${nextChunk.toFixed(2)}` }}
        </button>
      </template>
    </div>
  </div>
</template>

<style scoped>
.sar-card {
  margin-top: 10px;
  border-radius: 12px;
  border: 1px solid rgba(59, 130, 246, 0.3);
  background: rgba(59, 130, 246, 0.07);
  overflow: hidden;
  font-size: 12.5px;
}
.sar-head {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
  background: transparent;
  border: none;
  color: inherit;
  cursor: pointer;
  text-align: left;
}
.sar-head-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.sar-badge {
  flex: 0 0 auto;
  padding: 2px 7px;
  border-radius: 999px;
  background: rgba(59, 130, 246, 0.22);
  color: #60a5fa;
  font-size: 11px;
  font-weight: 700;
}
.sar-title {
  font-weight: 600;
  line-height: 1.35;
}
.sar-chevron {
  flex: 0 0 auto;
  font-size: 11px;
  opacity: 0.75;
}
.sar-body {
  padding: 0 12px 12px;
  display: grid;
  gap: 10px;
}
.sar-tip {
  margin: 0;
  opacity: 0.85;
  line-height: 1.5;
}
.sar-stats {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 6px;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.2);
}
.sar-btn-primary {
  width: 100%;
  padding: 9px 14px;
  border-radius: 10px;
  border: none;
  background: #2563eb;
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.sar-btn-primary:hover:not(:disabled) {
  background: #1d4ed8;
}
.sar-btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.sar-ok {
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(16, 185, 129, 0.14);
  border: 1px solid rgba(16, 185, 129, 0.35);
  color: #34d399;
  line-height: 1.45;
}
.sar-err {
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(239, 68, 68, 0.35);
  color: #f87171;
}
.sar-qr-box {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px;
  border-radius: 10px;
  background: rgba(0, 0, 0, 0.28);
}
.sar-qr-img {
  width: 112px;
  height: 112px;
  border-radius: 8px;
  background: #fff;
  padding: 4px;
  flex: 0 0 auto;
}
.sar-qr-info {
  display: grid;
  gap: 6px;
  min-width: 0;
}
.sar-qr-amt {
  font-size: 13px;
}
.sar-qr-sub {
  font-size: 11.5px;
  opacity: 0.75;
  line-height: 1.4;
}
.sar-qr-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.sar-link-btn {
  padding: 5px 10px;
  border-radius: 7px;
  background: #2563eb;
  color: #fff;
  text-decoration: none;
  font-size: 12px;
  font-weight: 600;
}
.sar-cancel-btn {
  padding: 5px 10px;
  border-radius: 7px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background: transparent;
  color: inherit;
  font-size: 12px;
  cursor: pointer;
}
</style>
