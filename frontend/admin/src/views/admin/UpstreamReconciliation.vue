<template>
  <div class="space-y-5 p-4 md:p-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-foreground">上游对账账本（GPTGET）</h1>
        <p class="text-xs text-muted-foreground mt-1">
          按期核对 GPTGET 扣款、退款与净应结金额，支持按平台单号 / 办理单号 / 外部单号反查
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border text-xs font-medium hover:bg-muted transition-colors"
          :disabled="loading"
          @click="refreshAll"
        >
          {{ loading ? '刷新中…' : '刷新账本' }}
        </button>
      </div>
    </div>

    <div v-if="errorMsg" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs text-red-700">
      {{ errorMsg }}
    </div>

    <!-- Top Summary Cards -->
    <div v-if="summary" class="grid grid-cols-2 md:grid-cols-5 gap-3">
      <div class="rounded-xl border bg-card p-4">
        <div class="text-xs text-muted-foreground">结算模式 / 当前期</div>
        <div class="mt-1.5 text-lg font-bold">
          第 {{ summary.current_period_no }} 期
          <span class="ml-1 text-xs font-normal text-muted-foreground">
            {{ summary.mode === 'credit_revolving' ? '授信循环' : '预付' }}
          </span>
        </div>
      </div>
      <div class="rounded-xl border bg-card p-4">
        <div class="text-xs text-muted-foreground">授信额度</div>
        <div class="mt-1.5 text-lg font-bold tabular-nums">¥{{ summary.credit_limit || '0.00' }}</div>
      </div>
      <div class="rounded-xl border bg-card p-4">
        <div class="text-xs text-muted-foreground">当前钱包余额</div>
        <div class="mt-1.5 text-lg font-bold tabular-nums text-emerald-600">¥{{ summary.wallet_balance || '0.00' }}</div>
      </div>
      <div class="rounded-xl border bg-card p-4">
        <div class="text-xs text-muted-foreground">选中账期扣款 / 退款</div>
        <div class="mt-1.5 text-sm font-semibold tabular-nums">
          扣 ¥{{ periodDetail?.total_debit_amount || '0.00' }} / 退 ¥{{ periodDetail?.total_refund_amount || '0.00' }}
        </div>
      </div>
      <div class="rounded-xl border border-primary/30 bg-primary/5 p-4">
        <div class="text-xs text-primary font-medium">选中账期净应结</div>
        <div class="mt-1.5 text-xl font-extrabold tabular-nums text-primary">
          ¥{{ periodDetail?.net_due_amount || '0.00' }}
        </div>
      </div>
    </div>

    <!-- Order Reference Lookup -->
    <div class="rounded-xl border bg-card p-4">
      <div class="flex flex-wrap items-center gap-2">
        <input
          v-model="lookupRef"
          type="text"
          class="flex-1 min-w-[240px] rounded-lg border bg-background px-3 py-2 text-xs outline-none focus:border-primary"
          placeholder="输入平台单号（AP.../DJ...）、办理单号（WF-...）或外部单号反查对账详情"
          @keydown.enter="doLookup"
        />
        <button
          type="button"
          class="px-4 py-2 rounded-lg bg-primary text-primary-foreground text-xs font-semibold disabled:opacity-50"
          :disabled="lookupBusy || !lookupRef.trim()"
          @click="doLookup"
        >
          {{ lookupBusy ? '查询中…' : '按单号反查' }}
        </button>
        <button
          v-if="lookupResult || lookupErr"
          type="button"
          class="px-3 py-2 rounded-lg border text-xs"
          @click="lookupResult = null; lookupErr = ''; lookupRef = ''"
        >
          清空
        </button>
      </div>
      <div v-if="lookupErr" class="mt-2 text-xs text-red-600">{{ lookupErr }}</div>
      <div v-if="lookupResult" class="mt-3 rounded-lg border bg-muted/30 p-3 text-xs grid grid-cols-2 md:grid-cols-4 gap-2">
        <div><span class="text-muted-foreground">归属账期：</span><strong>第 {{ lookupResult.period_no }} 期（{{ lookupResult.period_status === 'open' ? '进行中' : '已结清' }}）</strong></div>
        <div><span class="text-muted-foreground">来源：</span><strong>{{ sourceLabel(lookupResult.source) }}</strong></div>
        <div><span class="text-muted-foreground">商品：</span><strong>{{ lookupResult.product_name || '—' }}</strong></div>
        <div><span class="text-muted-foreground">扣款金额：</span><strong class="text-primary">¥{{ lookupResult.charged_amount }}</strong></div>
        <div><span class="text-muted-foreground">平台单号：</span><span class="font-mono">{{ lookupResult.order_no || '—' }}</span></div>
        <div><span class="text-muted-foreground">办理单号：</span><span class="font-mono">{{ lookupResult.workflow_no || '—' }}</span></div>
        <div><span class="text-muted-foreground">账号邮箱：</span><span>{{ lookupResult.account_email || '—' }}</span></div>
        <div><span class="text-muted-foreground">状态：</span><strong>{{ lookupResult.financial_status_label || lookupResult.financial_status }} / {{ lookupResult.code_status_label || lookupResult.code_status }}</strong></div>
      </div>
    </div>

    <!-- Period Selector Tabs -->
    <div v-if="summary?.periods?.length" class="flex flex-wrap items-center gap-2">
      <button
        v-for="p in summary.periods"
        :key="p.period_no"
        type="button"
        class="px-3 py-1.5 rounded-lg border text-xs font-medium transition-colors"
        :class="selectedPeriod === String(p.period_no) ? 'bg-primary text-primary-foreground border-primary' : 'bg-card hover:bg-muted'"
        @click="selectPeriod(String(p.period_no))"
      >
        第 {{ p.period_no }} 期
        <span class="ml-1 opacity-80">{{ p.status === 'open' ? '进行中' : '已结清' }}</span>
        <span class="ml-1 font-bold">¥{{ p.net_due_amount }}</span>
      </button>
    </div>

    <!-- Period Details: Debits & Refunds -->
    <div v-if="periodDetail" class="rounded-xl border bg-card overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b px-4 py-3">
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg text-xs font-semibold"
            :class="activeTab === 'debits' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-muted'"
            @click="activeTab = 'debits'"
          >
            扣款明细 ({{ periodDetail.debits?.length || 0 }})
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg text-xs font-semibold"
            :class="activeTab === 'refunds' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-muted'"
            @click="activeTab = 'refunds'"
          >
            退款明细 ({{ periodDetail.refunds?.length || 0 }})
          </button>
        </div>
        <div class="text-xs text-muted-foreground">
          流水区间：({{ periodDetail.from_wallet_tx_id }}, {{ periodDetail.to_wallet_tx_id }}]
          <span v-if="periodDetail.batch_no" class="ml-2 font-mono">结算单：{{ periodDetail.batch_no }}</span>
        </div>
      </div>

      <!-- Debits Table -->
      <div v-if="activeTab === 'debits'" class="overflow-x-auto">
        <table class="w-full text-xs">
          <thead class="bg-muted/40 text-muted-foreground">
            <tr>
              <th class="px-3 py-2.5 text-left">流水ID</th>
              <th class="px-3 py-2.5 text-left">来源</th>
              <th class="px-3 py-2.5 text-left">平台单号 / 外部单号</th>
              <th class="px-3 py-2.5 text-left">商品 / 邮箱</th>
              <th class="px-3 py-2.5 text-right">金额</th>
              <th class="px-3 py-2.5 text-left">履约 / 财务状态</th>
              <th class="px-3 py-2.5 text-left">时间</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="d in periodDetail.debits || []" :key="d.wallet_tx_id" class="hover:bg-muted/20">
              <td class="px-3 py-2.5 font-mono">#{{ d.wallet_tx_id }}</td>
              <td class="px-3 py-2.5">{{ sourceLabel(d.source) }}</td>
              <td class="px-3 py-2.5 font-mono">
                <div>{{ d.order_no || d.reference || '—' }}</div>
                <div v-if="d.external_order_no" class="text-[11px] text-muted-foreground">{{ d.external_order_no }}</div>
              </td>
              <td class="px-3 py-2.5">
                <div class="font-medium">{{ d.product_name || d.remark || '—' }}</div>
                <div v-if="d.account_email" class="text-[11px] text-muted-foreground">{{ d.account_email }}</div>
              </td>
              <td class="px-3 py-2.5 text-right font-bold tabular-nums">¥{{ d.amount }}</td>
              <td class="px-3 py-2.5">
                <span class="inline-block rounded px-1.5 py-0.5 text-[11px] bg-muted mr-1">{{ d.code_status_label || d.code_status }}</span>
                <span
                  class="inline-block rounded px-1.5 py-0.5 text-[11px]"
                  :class="d.financial_status === 'paid' ? 'bg-emerald-500/15 text-emerald-700' : 'bg-amber-500/15 text-amber-700'"
                >
                  {{ d.financial_status_label || d.financial_status }}
                </span>
              </td>
              <td class="px-3 py-2.5 text-muted-foreground whitespace-nowrap">{{ formatTime(d.created_at) }}</td>
            </tr>
            <tr v-if="!(periodDetail.debits?.length)">
              <td colspan="7" class="px-4 py-8 text-center text-muted-foreground">本期暂无扣款明细</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Refunds Table -->
      <div v-else class="overflow-x-auto">
        <table class="w-full text-xs">
          <thead class="bg-muted/40 text-muted-foreground">
            <tr>
              <th class="px-3 py-2.5 text-left">流水ID</th>
              <th class="px-3 py-2.5 text-left">平台单号 / 外部单号</th>
              <th class="px-3 py-2.5 text-left">退款方式</th>
              <th class="px-3 py-2.5 text-right">退款金额</th>
              <th class="px-3 py-2.5 text-left">备注</th>
              <th class="px-3 py-2.5 text-left">时间</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="r in periodDetail.refunds || []" :key="r.wallet_tx_id" class="hover:bg-muted/20">
              <td class="px-3 py-2.5 font-mono">#{{ r.wallet_tx_id }}</td>
              <td class="px-3 py-2.5 font-mono">
                <div>{{ r.order_no || '—' }}</div>
                <div v-if="r.external_order_no" class="text-[11px] text-muted-foreground">{{ r.external_order_no }}</div>
              </td>
              <td class="px-3 py-2.5">
                <span>{{ r.refunded_by_label || r.refunded_by }}</span>
                <span v-if="r.cross_period" class="ml-1.5 rounded bg-amber-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-amber-700">
                  跨期退单
                </span>
              </td>
              <td class="px-3 py-2.5 text-right font-bold tabular-nums text-emerald-600">-¥{{ r.amount }}</td>
              <td class="px-3 py-2.5 text-muted-foreground">{{ r.remark || '—' }}</td>
              <td class="px-3 py-2.5 text-muted-foreground whitespace-nowrap">{{ formatTime(r.created_at) }}</td>
            </tr>
            <tr v-if="!(periodDetail.refunds?.length)">
              <td colspan="6" class="px-4 py-8 text-center text-muted-foreground">本期暂无退款明细</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api/client'

const loading = ref(false)
const errorMsg = ref('')
const summary = ref<any>(null)
const selectedPeriod = ref('current')
const periodDetail = ref<any>(null)
const activeTab = ref<'debits' | 'refunds'>('debits')

const lookupRef = ref('')
const lookupBusy = ref(false)
const lookupErr = ref('')
const lookupResult = ref<any>(null)

function sourceLabel(src: string) {
  if (src === 'agent_api') return 'API 采购'
  if (src === 'mall') return '商城下单'
  if (src === 'manual_debit') return '代下单/调账'
  return src || '—'
}

function formatTime(iso: string) {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString('zh-CN', { hour12: false })
}

async function loadPeriods() {
  const res = await api.get('/admin/upstream-reconciliation/periods')
  summary.value = res.data?.data || null
  if (summary.value?.current_period_no && selectedPeriod.value === 'current') {
    selectedPeriod.value = String(summary.value.current_period_no)
  }
}

async function selectPeriod(periodNo: string) {
  selectedPeriod.value = periodNo
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await api.get(`/admin/upstream-reconciliation/periods/${encodeURIComponent(periodNo)}`)
    periodDetail.value = res.data?.data || null
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '加载账期明细失败'
  } finally {
    loading.value = false
  }
}

async function refreshAll() {
  loading.value = true
  errorMsg.value = ''
  try {
    await loadPeriods()
    await selectPeriod(selectedPeriod.value || 'current')
  } catch (e: any) {
    errorMsg.value = e?.response?.data?.msg || '加载上游对账账本失败'
  } finally {
    loading.value = false
  }
}

async function doLookup() {
  if (!lookupRef.value.trim() || lookupBusy.value) return
  lookupBusy.value = true
  lookupErr.value = ''
  lookupResult.value = null
  try {
    const res = await api.get(`/admin/upstream-reconciliation/orders/${encodeURIComponent(lookupRef.value.trim())}`)
    lookupResult.value = res.data?.data || null
  } catch (e: any) {
    lookupErr.value = e?.response?.data?.msg || '未找到对应对账订单'
  } finally {
    lookupBusy.value = false
  }
}

onMounted(refreshAll)
</script>
