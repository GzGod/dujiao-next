<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Store, X } from 'lucide-vue-next'

const { t } = useI18n()
const dialog = ref<HTMLDialogElement>()
const seenKey = 'xgai-partner-invitation-dismissed'
onMounted(() => {
  try {
    if (sessionStorage.getItem(seenKey)) return
  } catch { /* The invitation still works without browser storage. */ }
  dialog.value?.showModal()
})
function dismiss() {
  try { sessionStorage.setItem(seenKey, '1') } catch { /* Storage is optional. */ }
  dialog.value?.close()
}
</script>
<template>
  <dialog ref="dialog" class="invite" aria-labelledby="partner-invite-title" @click.self="dismiss" @cancel.prevent="dismiss">
    <div class="body">
      <button type="button" class="invite-close" :aria-label="t('xgai.partnerEntry.dismiss')" @click="dismiss"><X aria-hidden="true" /></button>
      <Store aria-hidden="true" />
      <h2 id="partner-invite-title">{{ t('xgai.partnerEntry.invite') }}</h2>
      <p>{{ t('xgai.partnerEntry.pitch') }}</p>
      <div class="actions">
        <RouterLink class="x-btn x-btn--primary" to="/partner/apply" @click="dismiss">{{ t('xgai.partnerEntry.explore') }}</RouterLink>
        <button class="x-btn" @click="dismiss">{{ t('xgai.partnerEntry.dismiss') }}</button>
      </div>
    </div>
  </dialog>
</template>
<style scoped>
.invite{position:fixed;inset:0;margin:auto;width:min(440px,calc(100% - 32px));padding:0;border:1px solid var(--x-line);border-radius:22px;background:var(--x-surface);color:var(--x-ink);box-shadow:0 24px 80px #0004}
.invite::backdrop{background:#1118;backdrop-filter:blur(4px)}
.invite-close{position:absolute;top:8px;right:8px;width:40px;height:40px;display:grid;place-items:center;color:var(--x-ink-2);border-radius:50%}.invite-close svg{width:18px}.body{position:relative;padding:clamp(22px,5vw,34px)}.body>svg{color:var(--x-blue);margin-bottom:14px}.body h2{font-size:26px;font-weight:700;line-height:1.25}.body p{margin:12px 0 24px;color:var(--x-ink-2);line-height:1.65}.actions{display:flex;gap:8px;flex-wrap:wrap}
</style>
