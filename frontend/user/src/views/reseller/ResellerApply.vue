<template>
  <section :class="state.profileStatus === 'active' ? 'w-full' : 'mx-auto w-full max-w-5xl space-y-5'">
    <ResellerPageState v-if="loading" loading :title="t('resellerConsole.common.loading')" />
    <Card v-else-if="error || !snapshot" class="space-y-4 p-6" role="alert">
      <p>{{ t('personalCenter.common.loadFailed') }}</p>
      <Button @click="load">{{ t('orders.filters.refresh') }}</Button>
    </Card>
    <ResellerSetupWizard v-else-if="state.profileStatus === 'active'" :snapshot="snapshot" />
    <Card v-else class="mx-auto max-w-xl space-y-5 p-6">
      <h1 class="text-2xl font-bold">{{ state.canApply ? t('resellerConsole.apply.title') : statusText }}</h1>
      <Alert v-if="alert || snapshot.profile?.reject_reason">
        <AlertDescription>{{ alert?.message || snapshot.profile?.reject_reason }}</AlertDescription>
      </Alert>
      <form v-if="state.canApply" class="space-y-4" @submit.prevent="submit">
            <Label for="apply-domain">{{ t('resellerConsole.domains.tableDomain') }}</Label>
            <Input id="apply-domain" v-model.trim="domain" required maxlength="253" placeholder="shop.example.com" autocapitalize="none" :spellcheck="false" :disabled="submitting" />
            <p class="text-xs text-muted-foreground">{{ t('resellerConsole.apply.domainInstructions') }}</p>
            <Label class="block text-sm font-semibold text-foreground">
              {{ t('personalCenter.reseller.applyReasonPlaceholder') }}
            </Label>
            <Textarea required v-model.trim="reason" rows="6" maxlength="500" :disabled="submitting" />
            <div class="flex items-center justify-between gap-3">
              <span class="text-xs text-muted-foreground">{{ reason.length }}/500</span>
              <Button type="submit" :disabled="submitting || !reason">
                {{ submitting ? t('personalCenter.reseller.applying') : t('personalCenter.reseller.applySubmit') }}
              </Button>
            </div>
          </form>
      <template v-else>
        <p v-if="snapshot.profile?.apply_domain" class="font-mono">{{ snapshot.profile.apply_domain }}</p>
        <p>{{ state.profileStatus === 'pending_review' ? t('resellerConsole.apply.waitReview') : t('resellerConsole.apply.unavailableDescription') }}</p>
        <Button variant="outline" @click="load">{{ t('orders.filters.refresh') }}</Button>
      </template>
    </Card>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ResellerSetupWizard from './ResellerSetupWizard.vue'
import { resellerAPI } from '../../api'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import ResellerPageState from '../../components/reseller-console/ResellerPageState.vue'

import { useResellerProfile } from '../../composables/reseller/useResellerProfile'
import { type PageAlert } from '../../utils/alerts'
import { getResellerProfileStatusKey } from '../../utils/resellerManagement'

const { t } = useI18n()
const { loading, snapshot, error, state, load } = useResellerProfile()
const submitting = ref(false)
const domain = ref('')
const reason = ref('')
const alert = ref<PageAlert | null>(null)

const statusText = computed(() => {
  const status = snapshot.value?.profile?.status
  if (!snapshot.value?.opened) return t('personalCenter.reseller.managementStatus.notOpened')
  return t(`personalCenter.reseller.profileStatusMap.${getResellerProfileStatusKey(status)}`)
})

const submit = async () => {
  alert.value = null
  submitting.value = true
  try {
    await resellerAPI.apply({ reason: reason.value, domain: domain.value })
    reason.value = ''
    await load()
    alert.value = { level: 'success', message: t('personalCenter.common.saveSuccess') }
  } catch (err) {
    // 透传后端细分错误（申请已关闭 / 账号被禁用等），失败兜底通用文案。
    const message = err instanceof Error && err.message ? err.message : t('personalCenter.common.saveFailed')
    alert.value = { level: 'error', message }
  } finally {
    submitting.value = false
  }
}

let timer: ReturnType<typeof setInterval>
onMounted(async () => {
  timer = setInterval(() => {
    if (!document.hidden && !loading.value && state.value.profileStatus === 'pending_review') void load()
  }, 15000)
  await load()
  domain.value = snapshot.value?.profile?.apply_domain || ''
})
onUnmounted(() => clearInterval(timer))
</script>
