<script setup lang="ts">
import { upgradeStatus } from '@/utils/upgradeStatus'
import { manualFulfillmentTargets } from '@/utils/manualFulfillment'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { useAdminAuthStore } from '@/stores/auth'
import type { AdminOrder, AdminOrderItem } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import { Copy } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { copyText } from '@/utils/clipboard'
import {
  orderStatusClass,
  orderStatusLabel,
} from '@/utils/status'
import { formatDate, formatMoney, getLocalizedText, toRFC3339 } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'
import RedemptionEvidenceTable from './components/RedemptionEvidenceTable.vue'
import IssuedCardsTable from './components/IssuedCardsTable.vue'
import OrderDetailDialog from './components/OrderDetailDialog.vue'
import OrderFulfillmentModal from './components/OrderFulfillmentModal.vue'
import { adminUrl } from '@/utils/adminBase'

const auth = useAdminAuthStore()
const riskFilter = ref<"all" | "pending_review" | "shadow" | "evaluated" | "released" | "rejected">("all")
const progressFilter = ref('__all__')
const progressOptions = ['unused', 'pending', 'submitted', 'processing', 'needs_action', 'completed', 'failed', 'destroyed', 'unknown', 'unsupported']
const sourceFilter = ref<'all' | 'main' | 'reseller'>('all')
const invoiceOnly = ref(false)
const showMoreFilters = ref(false)
const evidenceOpen = ref(false)
const evidenceOrderNo = ref('')
const view = ref<'orders' | 'issued'>('orders')
const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const orders = ref<AdminOrder[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})
const filters = reactive({
  orderNo: '',
  guestEmail: '',
  createdFrom: '',
  createdTo: '',
  status: '',
  userId: '',
  userKeyword: '',
  productKeyword: '',
  sortBy: '',
  sortOrder: '',
})

const handleCopyOrderNo = async (orderNo: string) => {
  try { await copyText(orderNo) } catch {}
}
const statusEdits = reactive<Record<number, string>>({})
const showDetail = ref(false)
const showFulfillmentModal = ref(false)
const selectedOrder = ref<AdminOrder | null>(null)
const fulfillmentParentId = ref<number | null>(null)
const maxRefundDays = ref(30)
const route = useRoute()
const { t, locale } = useI18n()
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)

const itemSkuLabel = (item: AdminOrderItem & Record<string, unknown>) =>
  formatSkuDisplayLabel((item as any)?.sku_snapshot, locale.value)

const isPaidOrder = (order: AdminOrder) =>
  ['paid', 'fulfilling', 'partially_delivered', 'delivered', 'completed'].includes(order.status)

const paymentChannelLabel = (raw?: string) => {
  const v = String(raw || '').toLowerCase()
  if (!v) return ''
  if (v.includes('alipay')) return '支付宝'
  if (v.includes('wechat') || v.includes('wxpay')) return '微信'
  if (v.includes('usdt') || v.includes('trc') || v.includes('erc') || v.includes('crypto')) return 'USDT'
  if (v === 'wallet') return '余额'
  return v.toUpperCase()
}

const orderFulfillmentKind = (order: AdminOrder) => {
  const items = [
    ...(order.items || []),
    ...((order.children || []).flatMap((c: any) => c.items || [])),
  ]
  if (items.some((i: any) => i.fulfillment_type === 'manual')) return 'manual'
  if (items.some((i: any) => i.fulfillment_type === 'upstream')) return 'upstream'
  if (items.some((i: any) => i.fulfillment_type === 'auto')) return 'auto'
  return ''
}

const riskHoldMeta = (status?: string) => {
  switch (status) {
    case 'pending_review':
      return { label: '风控待审', cls: 'border-amber-300 bg-amber-50 text-amber-700 dark:border-amber-700 dark:bg-amber-950/60 dark:text-amber-300' }
    case 'rejected':
      return { label: '涉诈拦截', cls: 'border-red-300 bg-red-50 text-red-700 dark:border-red-700 dark:bg-red-950/60 dark:text-red-300' }
    case 'released':
      return { label: '已核实放行', cls: 'border-emerald-300 bg-emerald-50 text-emerald-700 dark:border-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300' }
    default:
      return null
  }
}

const pageSummary = computed(() => {
  let paidCount = 0
  let totalAmount = 0
  let resellerProfit = 0
  let myProfit = 0
  for (const o of orders.value as any[]) {
    if (!isPaidOrder(o)) continue
    paidCount++
    totalAmount += Number(o.total_amount || 0)
    resellerProfit += Number(o.reseller_profit_amount || 0)
    myProfit += Number(o.my_profit_amount || 0)
  }
  return {
    paidCount,
    totalAmount: totalAmount.toFixed(2),
    resellerProfit: resellerProfit.toFixed(2),
    myProfit: myProfit.toFixed(2),
  }
})

const setSourceFilter = (val: 'all' | 'main' | 'reseller') => {
  sourceFilter.value = val
  fetchOrders(1)
}

const toggleInvoiceOnly = () => {
  invoiceOnly.value = !invoiceOnly.value
  fetchOrders(1)
}

const normalizeMaxRefundDays = (raw: unknown) => {
  const parsed = Number(raw)
  if (!Number.isFinite(parsed)) return 30
  const normalized = Math.trunc(parsed)
  if (normalized < 0) return 30
  if (normalized > 3650) return 3650
  return normalized
}

const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)

const parseSortValue = (value: string) => {
  if (!value) return {}
  const lastUnderscore = value.lastIndexOf('_')
  if (lastUnderscore <= 0) return {}
  const order = value.slice(lastUnderscore + 1)
  if (order !== 'asc' && order !== 'desc') return {}
  const field = value.slice(0, lastUnderscore)
  return { sort_by: field, sort_order: order }
}

const toQueryText = (value: unknown) => {
  if (Array.isArray(value)) return String(value[0] || '').trim()
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

let ordersRequest = 0
const fetchOrders = async (page = 1, options: ListFetchOptions = {}) => {
  const request = ++ordersRequest
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getOrders({
      page,
      page_size: pagination.value.page_size,
      redemption_progress: view.value === 'issued' ? normalizeFilterValue(progressFilter.value) || undefined : undefined,
      issued_only: view.value === 'issued' ? true : undefined,
      source: sourceFilter.value !== 'all' ? sourceFilter.value : undefined,
      need_invoice: invoiceOnly.value ? true : undefined,
      status: normalizeFilterValue(filters.status) || undefined,
      risk_hold_status: ['pending_review', 'released', 'rejected'].includes(riskFilter.value) ? riskFilter.value : undefined,
      risk_evaluated_only: riskFilter.value === "evaluated" ? true : undefined,
      risk_shadow_candidate: riskFilter.value === "shadow" ? true : undefined,
      user_id: filters.userId || undefined,
      user_keyword: filters.userKeyword || undefined,
      order_no: filters.orderNo || undefined,
      guest_email: filters.guestEmail || undefined,
      product_keyword: filters.productKeyword || undefined,
      created_from: toRFC3339(filters.createdFrom),
      created_to: toRFC3339(filters.createdTo),
      ...parseSortValue(normalizeFilterValue(filters.sortBy)),
    })
    if (request !== ordersRequest) return false
    orders.value = response.data.data || []
    pagination.value = response.data.pagination || pagination.value
    orders.value.forEach((order) => {
      statusEdits[order.id] = order.status
    })
    return true
  } catch (error) {
    if (request !== ordersRequest) return false
    if (!options.preserveRows) {
      orders.value = []
      pagination.value = { page: 1, page_size: pagination.value.page_size, total: 0, total_page: 0 }
    }
    return false
  } finally {
    if (request === ordersRequest) loading.value = false
  }
}

const fetchRefundConfig = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'order_config' })
    maxRefundDays.value = normalizeMaxRefundDays(res.data?.data?.max_refund_days)
  } catch {
    maxRefundDays.value = 30
  }
}

const switchView = (next: 'orders' | 'issued') => {
  if (view.value === next) return
  view.value = next
  orders.value = []
  fetchOrders(1)
}

const handleSearch = () => {
  fetchOrders(1)
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const refresh = () => {
  refreshList(() => fetchOrders(pagination.value.page, { preserveRows: true }))
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchOrders(page)
}

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchOrders(1)
}

const markCompleted = async (order: AdminOrder) => {
  if (!order || order.status !== 'delivered') return
  await adminAPI.updateOrderStatus(order.id, { status: 'completed' })
  fetchOrders(pagination.value.page)
}

const openManualDelivery = (order: AdminOrder) => {
  const targets = manualFulfillmentTargets(order)
  if (targets.length === 1) {
    openFulfillment(targets[0]!, targets[0]!.id === order.id ? undefined : order.id)
  } else {
    openDetail(order)
  }
}

const openDetail = (order: AdminOrder) => {
  showFulfillmentModal.value = false
  selectedOrder.value = order
  showDetail.value = true
}

const openDetailById = (orderId: number) => {
  if (!orderId || orderId <= 0) return
  showFulfillmentModal.value = false
  selectedOrder.value = { id: orderId } as AdminOrder
  showDetail.value = true
}

const openFulfillment = (order: AdminOrder, parentId?: number) => {
  showDetail.value = false
  fulfillmentParentId.value = parentId || null
  selectedOrder.value = order
  showFulfillmentModal.value = true
}

const handleDetailClose = (value: boolean) => {
  showDetail.value = value
  if (!value) {
    selectedOrder.value = null
  }
}

const openOrderEvidence = (orderNo: string) => {
  handleDetailClose(false)
  evidenceOrderNo.value = orderNo
  evidenceOpen.value = true
}

const handleFulfillmentClose = (value: boolean) => {
  showFulfillmentModal.value = value
  if (!value) {
    selectedOrder.value = null
    fulfillmentParentId.value = null
  }
}

const handleFulfillmentSuccess = (parentId?: number | null) => {
  showFulfillmentModal.value = false
  fulfillmentParentId.value = null
  if (parentId) {
    // Re-open detail dialog for the parent order
    selectedOrder.value = { id: parentId } as AdminOrder
    showDetail.value = true
  }
  fetchOrders(pagination.value.page)
}

const handleDetailOpenFulfillment = (order: AdminOrder, parentId?: number) => {
  openFulfillment(order, parentId)
}

const statusLabel = (status: string) => orderStatusLabel(t, status)

const statusClass = (status: string) => orderStatusClass(status)

onMounted(() => {
  const initialUserId = toQueryText(route.query.user_id)
  filters.userId = initialUserId

  fetchRefundConfig()
  fetchOrders()

  const orderId = Number(route.query.order_id)
  if (Number.isFinite(orderId) && orderId > 0) {
    openDetailById(orderId)
  }
})

watch(
  () => route.query.order_id,
  (value) => {
    const orderId = Number(value)
    if (Number.isFinite(orderId) && orderId > 0) {
      openDetailById(orderId)
    }
  }
)

watch(
  () => route.query.user_id,
  (value) => {
    filters.userId = toQueryText(value)
    fetchOrders(1)
  }
)
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h1 class="text-2xl font-semibold">{{ t('admin.orders.title') }}</h1>
      </div>
    </div>

    <div class="inline-flex gap-1 rounded-full border border-border bg-muted p-1" role="group" :aria-label="t('admin.orders.title')">
      <Button size="sm" :variant="!evidenceOpen && view === 'orders' ? 'default' : 'ghost'" :aria-pressed="!evidenceOpen && view === 'orders'" @click="evidenceOpen = false; switchView('orders')">{{ t('issuedCards.orders') }}</Button>
      <Button size="sm" :variant="!evidenceOpen && view === 'issued' ? 'default' : 'ghost'" :aria-pressed="!evidenceOpen && view === 'issued'" @click="evidenceOpen = false; switchView('issued')">{{ t('issuedCards.title') }}</Button>
      <Button v-if="auth.isSuper" size="sm" :variant="evidenceOpen ? 'default' : 'ghost'" :aria-pressed="evidenceOpen" @click="evidenceOrderNo = ''; evidenceOpen = true">{{ t('admin.orders.evidence.title') }}</Button>
    </div>

    <RedemptionEvidenceTable v-if="evidenceOpen && auth.isSuper" :key="evidenceOrderNo" :initial-order-no="evidenceOrderNo" />
    <template v-else>
    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
        <Select v-if="view === 'issued'" v-model="progressFilter" @update:modelValue="handleSearch">
          <SelectTrigger class="w-52" :aria-label="t('redemption.title')"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">{{ t('issuedCards.allProgress') }}</SelectItem>
            <SelectItem v-for="status in progressOptions" :key="status" :value="status">{{ t(status === 'unsupported' ? 'issuedCards.unsupported' : 'redemption.' + status) }}</SelectItem>
          </SelectContent>
        </Select>
        <Select v-if="auth.isSuper && view === 'orders'" v-model="riskFilter" @update:modelValue="debouncedSearch">
          <SelectTrigger class="w-full sm:w-48" :aria-label="t('admin.orders.riskTitle')"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{{ t('admin.orders.riskAll') }}</SelectItem>
            <SelectItem value="pending_review">{{ t('admin.orders.riskQueue') }}</SelectItem>
            <SelectItem value="evaluated">{{ t('admin.orders.riskEvaluated') }}</SelectItem>
            <SelectItem value="released">{{ t('admin.orders.riskReleased') }}</SelectItem>
            <SelectItem value="rejected">{{ t('admin.orders.riskRejected') }}</SelectItem>
            <SelectItem value="shadow">{{ t('admin.orders.riskShadowMatches') }}</SelectItem>
          </SelectContent>
        </Select>
        <div class="w-full md:w-52">
          <Input v-model="filters.orderNo" :placeholder="t('admin.orders.filterOrderNo')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-48">
          <Input v-model="filters.guestEmail" :placeholder="t('admin.orders.filterGuestEmail')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-40">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.orders.filterStatusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.orders.filterStatusAll') }}</SelectItem>
              <SelectItem value="pending_payment">{{ t('order.status.pending_payment') }}</SelectItem>
              <SelectItem value="paid">{{ t('order.status.paid') }}</SelectItem>
              <SelectItem value="fulfilling">{{ t('order.status.fulfilling') }}</SelectItem>
              <SelectItem value="partially_delivered">{{ t('order.status.partially_delivered') }}</SelectItem>
              <SelectItem value="partially_refunded">{{ t('order.status.partially_refunded') }}</SelectItem>
              <SelectItem value="delivered">{{ t('order.status.delivered') }}</SelectItem>
              <SelectItem value="completed">{{ t('order.status.completed') }}</SelectItem>
              <SelectItem value="canceled">{{ t('order.status.canceled') }}</SelectItem>
              <SelectItem value="refunded">{{ t('order.status.refunded') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <Button size="sm" variant="outline" class="w-full sm:w-auto" @click="showMoreFilters = !showMoreFilters">
          {{ showMoreFilters ? '收起筛选' : '更多筛选' }}
        </Button>
        <div class="hidden flex-1 sm:block"></div>
        <Button size="sm" class="w-full sm:w-auto" :disabled="refreshing" @click="refresh">{{ t('admin.common.refresh') }}</Button>
      </div>
      <div v-if="showMoreFilters" class="mt-3 flex flex-wrap items-center gap-3 border-t border-border/60 pt-3">
        <div class="w-full md:w-32">
          <Input v-model="filters.userId" :placeholder="t('admin.orders.filterUserId')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-52">
          <Input v-model="filters.userKeyword" :placeholder="t('admin.orders.filterUserKeyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-48">
          <Input v-model="filters.productKeyword" :placeholder="t('admin.orders.filterProductKeyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="flex w-full flex-col gap-2 md:w-auto md:flex-row md:flex-wrap md:items-center">
          <span class="text-xs text-muted-foreground whitespace-nowrap">{{ t('admin.orders.filterCreatedRange') }}</span>
          <Input
            v-model="filters.createdFrom"
            type="datetime-local"
            class="h-9 w-full md:w-auto"
            :placeholder="t('admin.orders.filterCreatedFrom')"
            @update:modelValue="handleSearch"
          />
          <span class="hidden text-muted-foreground md:inline">-</span>
          <Input
            v-model="filters.createdTo"
            type="datetime-local"
            class="h-9 w-full md:w-auto"
            :placeholder="t('admin.orders.filterCreatedTo')"
            @update:modelValue="handleSearch"
          />
        </div>
        <div class="w-full md:w-48">
          <Select v-model="filters.sortBy" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.orders.sortDefault')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.orders.sortDefault') }}</SelectItem>
              <SelectItem value="created_at_desc">{{ t('admin.orders.sortCreatedDesc') }}</SelectItem>
              <SelectItem value="created_at_asc">{{ t('admin.orders.sortCreatedAsc') }}</SelectItem>
              <SelectItem value="updated_at_desc">{{ t('admin.orders.sortUpdatedDesc') }}</SelectItem>
              <SelectItem value="updated_at_asc">{{ t('admin.orders.sortUpdatedAsc') }}</SelectItem>
              <SelectItem value="total_amount_desc">{{ t('admin.orders.sortAmountDesc') }}</SelectItem>
              <SelectItem value="total_amount_asc">{{ t('admin.orders.sortAmountAsc') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>

    <div v-if="view === 'orders'" class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3 text-xs">
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="text-muted-foreground mr-1">快捷筛选：</span>
        <Button size="xs" :variant="sourceFilter === 'all' ? 'default' : 'outline'" @click="setSourceFilter('all')">全部来源</Button>
        <Button size="xs" :variant="sourceFilter === 'main' ? 'default' : 'outline'" @click="setSourceFilter('main')">仅主站</Button>
        <Button size="xs" :variant="sourceFilter === 'reseller' ? 'default' : 'outline'" @click="setSourceFilter('reseller')">仅分站</Button>
        <Button size="xs" :variant="invoiceOnly ? 'default' : 'outline'" @click="toggleInvoiceOnly">仅需开票</Button>
      </div>
      <div class="flex flex-wrap items-center gap-4 text-muted-foreground">
        <span>本页成交：<strong class="font-mono text-foreground">{{ pageSummary.paidCount }} 单</strong></span>
        <span>成交总额：<strong class="font-mono text-foreground">¥{{ pageSummary.totalAmount }}</strong></span>
        <span>分销利润：<strong class="font-mono text-amber-600 dark:text-amber-400">¥{{ pageSummary.resellerProfit }}</strong></span>
        <span>本站毛利：<strong class="font-mono text-emerald-600 dark:text-emerald-400">¥{{ pageSummary.myProfit }}</strong></span>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto relative">
      <IssuedCardsTable :progress-filter="progressFilter" @progress-changed="refresh" v-if="view === 'issued'" :orders="orders" :loading="loading" @view="openDetail" />
      <Table v-else class="min-w-[960px]">
        <TableHeader class="bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="px-3 py-3">{{ t('admin.orders.table.id') }}</TableHead>
            <TableHead class="px-3 py-3 min-w-[170px]">订单号 / 来源</TableHead>
            <TableHead class="px-3 py-3 min-w-[170px]">商品 / 履约</TableHead>
            <TableHead class="px-3 py-3 min-w-[150px]">买家 / IP</TableHead>
            <TableHead class="px-3 py-3 min-w-[155px]">金额 / 利润</TableHead>
            <TableHead class="px-3 py-3">状态 / 风控</TableHead>
            <TableHead class="px-3 py-3">时间</TableHead>
            <TableHead class="px-3 py-3 min-w-[110px] text-right sticky right-0 bg-muted/40 z-10">{{ t('admin.orders.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="8" class="p-0">
              <TableSkeleton :columns="8" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="orders.length === 0">
            <TableCell colspan="8" class="px-4 py-8 text-center text-muted-foreground">{{ t('admin.orders.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="order in orders" :key="order.id" class="hover:bg-muted/30">
            <TableCell class="px-3 py-3 align-top">
              <IdCell :value="order.id" />
            </TableCell>
            <TableCell class="min-w-[170px] px-3 py-3 align-top">
              <div class="flex items-center gap-1.5">
                <span class="break-all font-mono font-medium text-foreground text-xs">{{ order.order_no }}</span>
                <button type="button" class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded border border-border/60 text-muted-foreground hover:text-foreground hover:border-border" :title="t('admin.common.copy')" @click="handleCopyOrderNo(order.order_no)">
                  <Copy class="h-3 w-3" />
                </button>
              </div>
              <div class="mt-1.5 flex flex-wrap items-center gap-1">
                <span v-if="(order as any).reseller_id" class="inline-flex items-center rounded border border-violet-200 bg-violet-50 px-1.5 py-0.5 text-[11px] font-medium text-violet-700 dark:border-violet-800 dark:bg-violet-950/50 dark:text-violet-300">
                  分站 · {{ (order as any).reseller_domain || `#${(order as any).reseller_id}` }}
                </span>
                <span v-else class="inline-flex items-center rounded border border-border/70 bg-muted/40 px-1.5 py-0.5 text-[11px] text-muted-foreground">
                  主站
                </span>
              </div>
            </TableCell>
            <TableCell class="min-w-[170px] px-3 py-3 align-top">
              <div v-if="order.upgrade" class="text-xs">GPT 套餐升级 · {{ order.upgrade.current_label }} → {{ order.upgrade.target_label }}<div class="text-muted-foreground">{{ upgradeStatus(order.upgrade.progress_status) }}</div></div>
              <div v-else-if="order.items && order.items.length > 0" class="space-y-1">
                <div v-for="item in order.items" :key="item.id" class="text-xs leading-snug">
                  <span class="text-foreground">{{ getLocalizedText(item.title) || '-' }}</span>
                  <span v-if="itemSkuLabel(item)" class="ml-1 text-muted-foreground">({{ itemSkuLabel(item) }})</span>
                  <span class="ml-1 font-medium text-muted-foreground">×{{ item.quantity }}</span>
                </div>
              </div>
              <span v-else class="text-xs text-muted-foreground">-</span>
              <div v-if="orderFulfillmentKind(order)" class="mt-1.5">
                <span v-if="orderFulfillmentKind(order) === 'manual'" class="inline-flex items-center rounded border border-amber-200 bg-amber-50 px-1.5 py-0.5 text-[11px] text-amber-700 dark:border-amber-800 dark:bg-amber-950/50 dark:text-amber-300">人工发货</span>
                <span v-else class="inline-flex items-center rounded border border-sky-200 bg-sky-50 px-1.5 py-0.5 text-[11px] text-sky-700 dark:border-sky-800 dark:bg-sky-950/50 dark:text-sky-300">上游自动</span>
              </div>
            </TableCell>
            <TableCell class="min-w-[150px] px-3 py-3 align-top text-xs text-muted-foreground">
              <div v-if="order.user_id">
                <div class="break-words text-foreground">{{ order.user_display_name || '-' }}</div>
                <div class="break-all text-muted-foreground">{{ order.user_email || '-' }}</div>
                <div class="mt-0.5">
                  <a :href="userDetailLink(order.user_id)" target="_blank" rel="noopener" class="text-primary underline-offset-4 hover:underline">#{{ order.user_id }}</a>
                </div>
              </div>
              <div v-else class="break-all">{{ t('admin.orders.guestLabel') }}: {{ order.guest_email || '-' }}</div>
              <div v-if="order.client_ip" class="mt-1 font-mono text-[11px] text-muted-foreground/80">IP: {{ order.client_ip }}</div>
            </TableCell>
            <TableCell class="min-w-[155px] px-3 py-3 align-top text-xs">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="font-mono font-semibold text-foreground">{{ formatMoney(order.total_amount, order.currency) }}</span>
                <span v-if="paymentChannelLabel((order as any).payment_channel_type)" class="inline-flex rounded border border-border/70 bg-muted/50 px-1.5 py-0.5 text-[10px] text-muted-foreground">
                  {{ paymentChannelLabel((order as any).payment_channel_type) }}
                </span>
              </div>
              <div v-if="(order as any).need_invoice" class="mt-1">
                <span class="inline-flex rounded border border-blue-200 bg-blue-50 px-1.5 py-0.5 text-[10px] font-medium text-blue-700 dark:border-blue-800 dark:bg-blue-950/50 dark:text-blue-300">
                  需开票 +{{ formatMoney((order as any).invoice_fee_amount, order.currency) }}
                </span>
              </div>
              <div v-if="isPaidOrder(order)" class="mt-1 space-y-0.5 text-[11px] font-mono">
                <div v-if="Number((order as any).reseller_profit_amount || 0) > 0" class="text-amber-600 dark:text-amber-400">
                  分销: +{{ formatMoney((order as any).reseller_profit_amount, order.currency) }}
                </div>
                <div v-if="(order as any).my_profit_amount !== undefined" class="text-emerald-600 dark:text-emerald-400">
                  我方: {{ Number((order as any).my_profit_amount) >= 0 ? '+' : '' }}{{ formatMoney((order as any).my_profit_amount, order.currency) }}
                </div>
              </div>
            </TableCell>
            <TableCell class="px-3 py-3 align-top whitespace-nowrap">
              <div class="flex flex-col items-start gap-1">
                <span class="inline-flex rounded-full border px-2 py-0.5 text-xs" :class="statusClass(order.status)">
                  {{ statusLabel(order.status) }}
                </span>
                <span v-if="riskHoldMeta((order as any).risk_hold_status)" class="inline-flex rounded-full border px-2 py-0.5 text-[11px] font-medium" :class="riskHoldMeta((order as any).risk_hold_status)!.cls">
                  {{ riskHoldMeta((order as any).risk_hold_status)!.label }}
                </span>
              </div>
            </TableCell>
            <TableCell class="px-3 py-3 align-top text-xs text-muted-foreground whitespace-nowrap">
              <div class="text-foreground">{{ formatDate(order.created_at) }}</div>
              <div class="mt-0.5 text-[11px] text-muted-foreground/80">更新: {{ formatDate(order.updated_at) }}</div>
            </TableCell>
            <TableCell class="min-w-[110px] px-3 py-3 align-top sticky right-0 bg-card z-10">
              <div class="flex flex-wrap items-center justify-end gap-1.5">
                <Button v-if="manualFulfillmentTargets(order).length" size="xs" variant="secondary" @click="openManualDelivery(order)">
                  {{ t('admin.orders.manualDeliveryAction') }}
                </Button>
                <Button v-if="order.status === 'delivered'" size="xs" variant="outline" @click="markCompleted(order)">
                  {{ t('admin.orders.markCompleted') }}
                </Button>
                <Button size="xs" variant="outline" @click="openDetail(order)">
                  {{ t('admin.orders.view') }}
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="changePage"
        @change-page-size="changePageSize"
      />
    </div>

    </template>

    <OrderDetailDialog
      :model-value="showDetail"
      :order="selectedOrder"
      site-currency=""
      :max-refund-days="maxRefundDays"
      :allow-redemption-evidence="auth.isSuper"
      @open-redemption-evidence="openOrderEvidence"
      @update:model-value="handleDetailClose"
      @refresh="refresh"
      @open-fulfillment="handleDetailOpenFulfillment"
    />

    <OrderFulfillmentModal
      :model-value="showFulfillmentModal"
      :order="selectedOrder"
      site-currency=""
      :parent-id="fulfillmentParentId"
      @update:model-value="handleFulfillmentClose"
      @success="handleFulfillmentSuccess"
    />
  </div>
</template>
