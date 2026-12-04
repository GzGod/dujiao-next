<template>
  <div class="space-y-6">
    <!-- 顶部说明 -->
    <div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h1 class="text-2xl font-bold tracking-tight text-foreground">Telegram 实时通知</h1>
        <p class="mt-1 text-sm text-muted-foreground">
          一键绑定官方通知 Bot，分站新订单、发卡异常、卡密核销与提现进度实时推送到你的 Telegram。
        </p>
      </div>
      <div class="flex items-center gap-2">
        <Button v-if="config.bound" variant="outline" size="sm" :disabled="testing" @click="sendTest">
          <Send class="mr-1.5 h-4 w-4" />
          {{ testing ? '发送中...' : '发送测试消息' }}
        </Button>
      </div>
    </div>

    <!-- 绑定状态卡片 -->
    <Card class="p-6">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex items-start gap-3.5">
          <div
            class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl"
            :class="config.bound ? 'bg-emerald-500/15 text-emerald-400' : 'bg-sky-500/15 text-sky-400'"
          >
            <Send class="h-5 w-5" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-base font-semibold text-foreground">
                {{ config.bound ? '已绑定 Telegram 通知' : '尚未绑定 Telegram' }}
              </h2>
              <span
                class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="config.bound ? 'bg-emerald-500/15 text-emerald-400' : 'bg-amber-500/15 text-amber-400'"
              >
                {{ config.bound ? '推送已就绪' : '待绑定' }}
              </span>
            </div>
            <p v-if="config.bound" class="mt-1 text-sm text-muted-foreground">
              接收账号：<span class="font-mono text-foreground">{{ config.tg_username ? `@${config.tg_username}` : config.tg_chat_id }}</span>
              <span class="mx-2 opacity-40">·</span>
              Chat ID：<span class="font-mono text-foreground">{{ config.tg_chat_id }}</span>
            </p>
            <p v-else class="mt-1 text-sm text-muted-foreground">
              点击右侧按钮打开官方 Bot <span class="font-mono text-foreground">@{{ config.bot_username || 'xuegaoai_notify_bot' }}</span>，发送 <code class="rounded bg-muted px-1.5 py-0.5 text-xs">/start</code> 即可自动完成绑定。
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2.5">
          <template v-if="config.bound">
            <Button variant="outline" size="sm" :disabled="unbinding" @click="unbindTelegram">
              {{ unbinding ? '解绑中...' : '解除绑定' }}
            </Button>
          </template>
          <template v-else>
            <Button size="sm" :disabled="generating" @click="startBind">
              <ExternalLink class="mr-1.5 h-4 w-4" />
              {{ generating ? '生成中...' : '一键打开 TG 绑定' }}
            </Button>
            <Button variant="outline" size="sm" :disabled="loading" @click="loadConfig">
              <RefreshCw class="mr-1.5 h-4 w-4" :class="{ 'animate-spin': loading }" />
              刷新状态
            </Button>
          </template>
        </div>
      </div>

      <!-- 一次性绑定码提示 -->
      <div
        v-if="!config.bound && bindInfo"
        class="mt-5 flex flex-col gap-3 rounded-xl border border-border/70 bg-muted/30 p-4 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="space-y-1 text-sm">
          <p class="font-medium text-foreground">若未自动跳转，请向 @{{ bindInfo.bot_username }} 发送以下绑定指令：</p>
          <p class="font-mono text-xs text-muted-foreground">/start {{ bindInfo.token }}</p>
        </div>
        <div class="flex items-center gap-2">
          <Button variant="outline" size="sm" @click="copyBindCommand">
            <Copy class="mr-1.5 h-3.5 w-3.5" />
            复制指令
          </Button>
          <a
            :href="bindInfo.deep_link"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex h-8 items-center justify-center rounded-md bg-primary px-3 text-xs font-medium text-primary-foreground transition-colors hover:bg-primary/90"
          >
            打开 Telegram
          </a>
        </div>
      </div>
    </Card>

    <!-- 推送事件开关 + 预览 -->
    <div class="grid gap-6 lg:grid-cols-12">
      <Card class="p-6 lg:col-span-7">
        <div class="mb-4 flex items-center justify-between">
          <div>
            <h2 class="text-base font-semibold text-foreground">推送事件设置</h2>
            <p class="mt-0.5 text-xs text-muted-foreground">按需开启你关心的分站事件，保存后立即生效</p>
          </div>
          <label class="inline-flex cursor-pointer items-center gap-2 text-sm font-medium text-foreground">
            <input v-model="form.enabled" type="checkbox" class="h-4 w-4 accent-primary" />
            启用推送总开关
          </label>
        </div>

        <div class="divide-y divide-border/60">
          <label
            v-for="item in eventOptions"
            :key="item.key"
            class="flex cursor-pointer items-start justify-between gap-4 py-3.5 first:pt-1 last:pb-1"
          >
            <div>
              <p class="text-sm font-medium text-foreground">{{ item.title }}</p>
              <p class="mt-0.5 text-xs text-muted-foreground">{{ item.desc }}</p>
            </div>
            <input
              v-model="form.events[item.key]"
              type="checkbox"
              :disabled="!form.enabled"
              class="mt-1 h-4 w-4 shrink-0 accent-primary disabled:opacity-40"
            />
          </label>
        </div>

        <div class="mt-6 flex items-center justify-end gap-3 border-t border-border/60 pt-4">
          <span v-if="statusMsg" class="text-xs text-emerald-400">{{ statusMsg }}</span>
          <Button size="sm" :disabled="saving" @click="saveConfig">
            {{ saving ? '保存中...' : '保存通知设置' }}
          </Button>
        </div>
      </Card>

      <!-- 实时推送样式预览 -->
      <Card class="p-6 lg:col-span-5">
        <h2 class="text-base font-semibold text-foreground">推送消息预览</h2>
        <p class="mt-0.5 text-xs text-muted-foreground">站长在 Telegram 中实际收到的消息格式</p>

        <div class="mt-4 rounded-xl border border-border/70 bg-muted/30 p-4 font-mono text-xs leading-relaxed text-foreground">
          <p class="font-semibold text-sky-400">🔔 分站订单已发卡</p>
          <p class="mt-2">订单号：DJ20261204073648564458</p>
          <p>商品：ChatGPT Plus 代充月卡</p>
          <p>实付金额：¥145.00</p>
          <p>预计分润：+¥25.00</p>
          <p>卡密：XGAI-8F3K-92LM-P04X</p>
          <p>核销状态：待客户核销</p>
          <p class="mt-2 text-muted-foreground">时间：2026-12-05 00:55:12</p>
        </div>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Copy, ExternalLink, RefreshCw, Send } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { userApi } from '../../api'

type EventKey = 'order_paid' | 'delivery_result' | 'redemption_update' | 'withdraw_update'

const eventOptions: Array<{ key: EventKey; title: string; desc: string }> = [
  { key: 'order_paid', title: '新订单 / 付款成功', desc: '客户下单并完成支付时，推送订单号、商品、金额与预计分润' },
  { key: 'delivery_result', title: '发卡成功 / 发卡异常', desc: '自动发卡完成或采购/发卡异常时立即提醒，方便及时跟进' },
  { key: 'redemption_update', title: '卡密核销动态', desc: '客户提交核销、核销成功或核销失败时同步通知站长' },
  { key: 'withdraw_update', title: '提现进度通知', desc: '提现申请审核通过、已打款或被驳回时推送结果' },
]

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const generating = ref(false)
const unbinding = ref(false)
const statusMsg = ref('')

const config = reactive({
  bound: false,
  bot_username: 'xuegaoai_notify_bot',
  tg_chat_id: '',
  tg_username: '',
})

const form = reactive<{ enabled: boolean; events: Record<EventKey, boolean> }>({
  enabled: true,
  events: {
    order_paid: true,
    delivery_result: true,
    redemption_update: true,
    withdraw_update: true,
  },
})

const bindInfo = ref<{ token: string; bot_username: string; deep_link: string } | null>(null)

const loadConfig = async () => {
  loading.value = true
  try {
    const res = await userApi.get('/reseller/telegram-notify')
    const data = res?.data?.data || res?.data || {}
    config.bound = Boolean(data.bound)
    config.bot_username = data.bot_username || 'xuegaoai_notify_bot'
    config.tg_chat_id = data.tg_chat_id || ''
    config.tg_username = data.tg_username || ''
    form.enabled = data.enabled !== false
    if (data.events) {
      form.events.order_paid = data.events.order_paid !== false
      form.events.delivery_result = data.events.delivery_result !== false
      form.events.redemption_update = data.events.redemption_update !== false
      form.events.withdraw_update = data.events.withdraw_update !== false
    }
  } finally {
    loading.value = false
  }
}

const startBind = async () => {
  generating.value = true
  try {
    const res = await userApi.post('/reseller/telegram-notify/bind-token')
    const data = res?.data?.data || res?.data || {}
    bindInfo.value = {
      token: data.token || 'bind_demo_8821',
      bot_username: data.bot_username || config.bot_username,
      deep_link: data.deep_link || `https://t.me/${config.bot_username}?start=${data.token || 'bind_demo_8821'}`,
    }
    window.open(bindInfo.value.deep_link, '_blank', 'noopener,noreferrer')
  } finally {
    generating.value = false
  }
}

const copyBindCommand = async () => {
  if (!bindInfo.value) return
  await navigator.clipboard?.writeText(`/start ${bindInfo.value.token}`)
  statusMsg.value = '绑定指令已复制'
  setTimeout(() => { statusMsg.value = '' }, 2500)
}

const saveConfig = async () => {
  saving.value = true
  statusMsg.value = ''
  try {
    await userApi.put('/reseller/telegram-notify', {
      enabled: form.enabled,
      events: { ...form.events },
    })
    statusMsg.value = '通知设置已保存'
    setTimeout(() => { statusMsg.value = '' }, 2500)
  } finally {
    saving.value = false
  }
}

const sendTest = async () => {
  testing.value = true
  statusMsg.value = ''
  try {
    await userApi.post('/reseller/telegram-notify/test')
    statusMsg.value = '测试消息已发送，请查看 Telegram'
    setTimeout(() => { statusMsg.value = '' }, 3000)
  } finally {
    testing.value = false
  }
}

const unbindTelegram = async () => {
  unbinding.value = true
  try {
    await userApi.post('/reseller/telegram-notify/unbind')
    config.bound = false
    config.tg_chat_id = ''
    config.tg_username = ''
    bindInfo.value = null
  } finally {
    unbinding.value = false
  }
}

onMounted(loadConfig)
</script>
