<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, RefreshCw } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminOrder, AdminProcurementOrder } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { formatDate, getLocalizedText } from '@/utils/format'
import { adminUrl } from '@/utils/adminBase'
import { copyText } from '@/utils/clipboard'
import { notifyError } from '@/utils/notify'
import { formatSkuDisplayLabel } from '@/utils/sku'
import { issuedCardRecords, isCompletedRedemption } from '@/utils/issuedCards'
import TableSkeleton from '@/components/TableSkeleton.vue'

const props = defineProps<{ orders: AdminOrder[]; loading: boolean; progressFilter?: string }>()
const emit = defineEmits<{ (e: 'view', order: AdminOrder): void; (e: 'progress-changed'): void }>()
const { t, te, locale } = useI18n()
const rows = computed(() => issuedCardRecords(props.orders))
const upstreamRows = computed(() => rows.value.filter(row => row.fulfillment.type === 'upstream'))
const reasonLabelMap: Record<string, string> = {
  session_expired: 'Session 已失效',
  account_risk_restricted: '账号触发安全风控',
  app_store_unsupported: '苹果/谷歌商店订阅',
  eligibility_rejected: '账号不符合开通条件',
  account_delinquent: '账号存在未付欠费账单',
  quote_exceeded: '升级报价已过期',
  payment_declined_unpaid: '未扣款支付拒绝',
  agent_paused: '代理主动暂停释放',
  needs_info: '需补交 Session',
}
const formatReason = (d: any): string => {
  const code = String(d?.failure_reason || d?.release_reason || '').trim()
  const msg = String(d?.action_message || '').trim()
  if (code && reasonLabelMap[code]) return msg ? `${reasonLabelMap[code]}：${msg}` : reasonLabelMap[code]
  if (msg) return msg
  if (code) return code
  return ''
}
const states = ref<Record<number, { statuses: Array<{ status: string; reason: string }>; upstreamCodes: Array<{ orderNo: string; rawCode: string }>; error: boolean; checked: string }>>({})
const refreshing = ref(false)
const copied = ref('')
let generation = 0
let timer: ReturnType<typeof setTimeout> | undefined
let copyTimer: ReturnType<typeof setTimeout> | undefined
function progressGroup(status: string) {
  if (status === 'inactive') return 'unused'
  if (status === 'success' || status === 'succeeded') return 'completed'
  if (status === 'needs_info') return 'needs_action'
  return te(`redemption.${status}`) ? status : 'unknown'
}
const statusLabel = (status: string) => t(`redemption.${progressGroup(status)}`)
function schedule() {
  if (!upstreamRows.value.length) return
  timer = setTimeout(() => { if (!document.hidden) void refreshProgress(); else schedule() }, 30000)
}
async function refreshProgress() {
  if (refreshing.value) return
  const current = generation
  const queue = [...new Map(upstreamRows.value.map(row => [row.order.id, row.order])).values()]
  refreshing.value = true
  clearTimeout(timer)
  async function worker() {
    while (queue.length && current === generation) {
      const order = queue.shift()!
      try {
        const response = await adminAPI.getProcurementOrders({ order_no: order.order_no, page_size: 100, progress_only: true })
        if (current !== generation) return
        const procurements = (response.data.data || []) as AdminProcurementOrder[]
        const statuses: Array<{ status: string; reason: string }> = []
        const upstreamCodes: Array<{ orderNo: string; rawCode: string }> = []
        let error = false
        for (const procurement of procurements.filter(p => p.upstream_order_no)) {
          if (current !== generation) return
          const rawCode = String((procurement as any).upstream_payload || '').trim()
          upstreamCodes.push({ orderNo: String(procurement.upstream_order_no || ''), rawCode })
          if (isCompletedRedemption(procurement.observed_progress)) {
            statuses.push({ status: 'completed', reason: '' })
            continue
          }
          try {
            const result = await adminAPI.getProcurementRedemption(procurement.id)
            const d = result.data.data as any
            statuses.push({ status: String(d?.progress_status || 'unknown'), reason: formatReason(d) })
          } catch { error = true }
        }
        if (current === generation) states.value[order.id] = { statuses, upstreamCodes, error, checked: new Date().toLocaleTimeString() }
      } catch {
        if (current === generation) states.value[order.id] = { statuses: [], upstreamCodes: [], error: true, checked: new Date().toLocaleTimeString() }
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(3, queue.length) }, worker))
  if (current !== generation) return
  refreshing.value = false
  schedule()
  const filter = props.progressFilter
  if (filter && filter !== '__all__' && upstreamRows.value.some(row => {
    const state = states.value[row.order.id]
    return state && !state.error && state.statuses.length > 0 &&
      state.statuses.every(item => progressGroup(item.status) !== filter)
  })) emit('progress-changed')
}
async function copy(content: string, key: string) {
  try {
    await copyText(content)
    copied.value = key
    clearTimeout(copyTimer)
    copyTimer = setTimeout(() => { copied.value = '' }, 2000)
  } catch { notifyError(t('admin.common.copyFailed')) }
}
watch(() => props.orders, () => {
  generation++; clearTimeout(timer); states.value = {}; refreshing.value = false; copied.value = ''; void refreshProgress()
}, { immediate: true })
onUnmounted(() => { generation++; clearTimeout(timer); clearTimeout(copyTimer) })
</script>

<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-3 px-4 pt-4">
      <p class="max-w-3xl text-xs leading-relaxed text-muted-foreground">{{ t('issuedCards.hint') }}</p>
      <Button v-if="upstreamRows.length" size="sm" variant="outline" :disabled="refreshing || loading" @click="refreshProgress">
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': refreshing }" />{{ t('redemption.refresh') }}
      </Button>
    </div>
    <Table class="min-w-[1120px]">
      <TableHeader>
        <TableRow>
          <TableHead class="px-4">{{ t('admin.orders.table.orderNo') }}</TableHead>
          <TableHead class="px-4">{{ t('admin.orders.table.items') }}</TableHead>
          <TableHead class="px-4">{{ t('issuedCards.buyer') }}</TableHead>
          <TableHead class="px-4">{{ t('issuedCards.content') }}</TableHead>
          <TableHead class="px-4">{{ t('issuedCards.deliveredAt') }}</TableHead>
          <TableHead class="px-4">{{ t('redemption.title') }}</TableHead>
          <TableHead class="px-4 text-right">{{ t('admin.orders.table.action') }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-if="loading"><TableCell :colspan="7" class="p-0"><TableSkeleton :columns="7" :rows="5" /></TableCell></TableRow>
        <TableRow v-else-if="!rows.length"><TableCell :colspan="7" class="p-8 text-center text-muted-foreground">{{ t('issuedCards.empty') }}</TableCell></TableRow>
        <TableRow v-for="row in loading ? [] : rows" :key="row.key">
          <TableCell class="min-w-40 px-4 align-top">
            <button class="text-left font-mono text-xs text-primary hover:underline break-all" @click="emit('view', row.buyer)">{{ row.buyer.order_no }}</button>
            <div v-if="row.order.id !== row.buyer.id" class="mt-1 break-all font-mono text-xs text-muted-foreground">{{ row.order.order_no }}</div>
          </TableCell>
          <TableCell class="min-w-36 px-4 align-top">
            <div v-for="item in row.order.items || []" :key="item.id" class="text-xs">{{ getLocalizedText(item.title) || '-' }} <span v-if="formatSkuDisplayLabel(item.sku_snapshot, locale)" class="text-muted-foreground">({{ formatSkuDisplayLabel(item.sku_snapshot, locale) }})</span> <span class="text-muted-foreground">×{{ item.quantity }}</span></div>
          </TableCell>
          <TableCell class="min-w-44 px-4 align-top text-xs">
            <template v-if="row.buyer.user_id">
              <a :href="adminUrl(`/users/${row.buyer.user_id}`)" target="_blank" rel="noopener" class="text-primary hover:underline">{{ row.buyer.user_display_name || `#${row.buyer.user_id}` }}</a>
              <div class="mt-1 break-all text-muted-foreground">{{ row.buyer.user_email || '-' }}</div>
            </template>
            <template v-else><span class="text-muted-foreground">{{ t('admin.orders.guestLabel') }}</span><div class="mt-1 break-all">{{ row.buyer.guest_email || '-' }}</div></template>
          </TableCell>
          <TableCell class="min-w-72 max-w-[420px] px-4 align-top">
            <div v-if="row.content" class="space-y-1.5">
              <div class="flex items-start justify-between gap-2 rounded-lg border border-border bg-muted/40 px-2.5 py-1.5">
                <div class="min-w-0 flex-1">
                  <div v-if="states[row.order.id]?.upstreamCodes?.length" class="text-[10px] font-medium text-muted-foreground mb-0.5">客户核销码</div>
                  <pre class="max-h-24 overflow-y-auto whitespace-pre-wrap break-all font-mono text-[11px] leading-snug text-foreground">{{ row.content }}</pre>
                </div>
                <button
                  type="button"
                  class="inline-flex h-6 shrink-0 items-center gap-1 rounded-md border border-border/70 bg-background px-2 text-[11px] text-muted-foreground hover:border-border hover:text-foreground"
                  @click="copy(row.content, row.key)"
                >
                  <Copy class="size-3" />{{ copied === row.key ? t('issuedCards.copied') : t('admin.common.copy') }}
                </button>
              </div>
              <template v-for="(up, idx) in (states[row.order.id]?.upstreamCodes || [])" :key="`${row.key}-up-${idx}`">
                <div v-if="up.rawCode && up.rawCode !== row.content" class="flex items-start justify-between gap-2 rounded-lg border border-amber-200/80 dark:border-amber-800/70 bg-amber-50/60 dark:bg-amber-950/30 px-2.5 py-1.5">
                  <div class="min-w-0 flex-1">
                    <div class="text-[10px] font-medium text-amber-700 dark:text-amber-300 mb-0.5">上游原码</div>
                    <div class="break-all font-mono text-[11px] leading-snug text-foreground">{{ up.rawCode }}</div>
                  </div>
                  <button
                    type="button"
                    class="inline-flex h-6 shrink-0 items-center gap-1 rounded-md border border-amber-200 dark:border-amber-800 bg-background/80 px-2 text-[11px] text-amber-700 dark:text-amber-300 hover:bg-background"
                    @click="copy(up.rawCode, `${row.key}-raw-${idx}`)"
                  >
                    <Copy class="size-3" />{{ copied === `${row.key}-raw-${idx}` ? t('issuedCards.copied') : '原码' }}
                  </button>
                </div>
                <div v-if="up.orderNo" class="flex items-center justify-between gap-2 rounded-lg border border-border/60 bg-muted/20 px-2.5 py-1">
                  <div class="min-w-0 flex-1 truncate font-mono text-[11px] text-muted-foreground" :title="up.orderNo">
                    <span class="mr-1 font-sans text-[10px]">单号:</span>{{ up.orderNo }}
                  </div>
                  <button
                    type="button"
                    class="inline-flex h-5 shrink-0 items-center gap-1 rounded border border-border/60 bg-background px-1.5 text-[10px] text-muted-foreground hover:text-foreground"
                    @click="copy(up.orderNo, `${row.key}-no-${idx}`)"
                  >
                    <Copy class="size-2.5" />{{ copied === `${row.key}-no-${idx}` ? '已复制' : '复制' }}
                  </button>
                </div>
              </template>
            </div>
            <span v-else class="text-xs text-muted-foreground">{{ t('issuedCards.noContent') }}</span>
          </TableCell>
          <TableCell class="whitespace-nowrap px-4 align-top text-xs text-muted-foreground">{{ formatDate(row.fulfillment.delivered_at || row.fulfillment.created_at) }}</TableCell>
          <TableCell class="min-w-44 px-4 align-top text-xs">
            <span v-if="row.fulfillment.type !== 'upstream'" class="text-muted-foreground">{{ t('issuedCards.unsupported') }}</span>
            <template v-else-if="states[row.order.id]">
              <div v-for="(item, index) in states[row.order.id]!.statuses" :key="index" class="mb-1.5 space-y-1">
                <div class="inline-flex rounded-full bg-accent px-2.5 py-1 text-accent-foreground">{{ statusLabel(item.status) }}</div>
                <p v-if="item.reason" class="max-w-56 line-clamp-3 text-[11px] leading-snug text-amber-700 dark:text-amber-300" :title="item.reason">{{ item.reason }}</p>
              </div>
              <p v-if="states[row.order.id]!.error" class="text-destructive">{{ t('redemption.error') }}</p>
              <p v-else-if="!states[row.order.id]!.statuses.length" class="text-muted-foreground">{{ t('redemption.unknown') }}</p>
              <p class="mt-1 text-[11px] text-muted-foreground">{{ t('redemption.checked') }} {{ states[row.order.id]!.checked }}</p>
            </template>
            <span v-else class="text-muted-foreground" role="status">{{ t('issuedCards.loading') }}</span>
          </TableCell>
          <TableCell class="px-4 align-top text-right"><Button size="xs" variant="outline" @click="emit('view', row.buyer)">{{ t('admin.orders.view') }}</Button></TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
