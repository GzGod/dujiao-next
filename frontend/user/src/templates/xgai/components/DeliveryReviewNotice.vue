<template>
  <section class="delivery-review" role="status">
    <p>{{ t('payment.deliveryUnderReview') }}</p>
    <a v-if="supportUrl" class="x-btn x-btn--primary" :href="supportUrl" target="_blank" rel="noopener noreferrer">
      {{ t('payment.reviewContact') }}
    </a>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../../../stores/app'

const props = defineProps<{ orderNo: string }>()
const { t } = useI18n()
const appStore = useAppStore()
const supportUrl = computed(() => {
  const c = appStore.config?.contact as { telegram?: string; support_url?: string } | undefined
  const base = String(c?.telegram || c?.support_url || '').trim() || (appStore.isResellerTenant ? '' : 'https://t.me/xuegaozhanshen')
  if (!base) return ''
  const sep = base.includes('?') ? '&' : '?'
  return base + sep + 'text=' + encodeURIComponent(t('payment.reviewContactDraft', { order: props.orderNo }))
})
</script>

<style scoped>
.delivery-review { display: grid; justify-items: start; gap: 12px; padding-block: 12px; color: var(--x-ink); }
.delivery-review p { margin: 0; }
.inline-pay__result .delivery-review { justify-items: center; }
</style>
