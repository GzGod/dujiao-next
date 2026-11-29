<script setup lang="ts">
import { Code2, Store } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const options = [
  { key: 'store', icon: Store, to: '/reseller/apply' },
  { key: 'api', icon: Code2, to: '/me/api' },
]
</script>
<template>
  <main class="x-container partners">
    <h1>{{ t('xgai.partnerEntry.apply') }}</h1>
    <p>{{ t('xgai.partnerEntry.choose') }}</p>
    <div class="options">
      <article v-for="option in options" :key="option.key">
        <component :is="option.icon" aria-hidden="true" />
        <h2>{{ t('xgai.partnerEntry.' + option.key) }}</h2>
        <p>{{ t('xgai.partnerEntry.' + option.key + 'Intro') }}</p>
        <div class="links">
          <RouterLink class="x-btn x-btn--primary" :to="option.to">{{ t('xgai.partnerEntry.' + option.key + 'Apply') }}</RouterLink>
          <RouterLink v-if="option.key === 'api'" class="x-link" to="/api-docs">{{ t('xgai.partnerEntry.docs') }}</RouterLink>
        </div>
      </article>
    </div>
  </main>
</template>
<style scoped>
.partners{padding-block:clamp(30px,5vw,72px)}h1,h2{font-weight:700;color:var(--x-ink)}h1{font-size:clamp(32px,5vw,52px)}h2{font-size:24px;margin:12px 0 6px}p{color:var(--x-ink-2);line-height:1.7}.options{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr));gap:16px;margin-top:24px}.options article{display:flex;flex-direction:column;padding:clamp(20px,3vw,34px);background:var(--x-surface);border:1px solid var(--x-line);border-radius:20px}.options svg{color:var(--x-blue)}.links{display:flex;align-items:center;flex-wrap:wrap;gap:16px;margin-top:auto;padding-top:22px}
</style>
