<template>
  <div class="space-y-5">
    <header>
      <p class="text-sm text-muted-foreground">{{ profileDomain }}</p>
      <h1 class="text-3xl font-bold">{{ w('title') }}</h1>
    </header>
    <nav class="flex flex-wrap gap-2" :aria-label="w('title')">
      <Button v-for="(name, index) in labels" :key="name" :variant="step === index ? 'default' : 'outline'"
        :aria-current="step === index ? 'step' : undefined" @click="selectStep(index)">
        {{ index + 1 }} · {{ name }}
      </Button>
    </nav>
    <p v-if="notice" role="status" class="text-sm text-foreground">{{ notice }}</p>
    <p v-if="busy">{{ t('resellerConsole.common.loading') }}</p>
    <template v-else-if="step !== null">
      <ResellerSiteConfigPanel v-if="step === 0" embedded @saved="selectStep(1)" />
      <template v-if="step === 1">
        <ResellerProductSettingsPanel embedded />
        <Button @click="checkProducts">{{ w('continue') }}</Button>
      </template>
      <template v-if="step === 2">
        <ResellerDomains />
        <Button @click="refresh(true)">{{ w('check') }}</Button>
      </template>
      <section v-if="step === 3" class="space-y-4 rounded-xl border bg-card p-6">
        <h2 class="text-xl font-bold">{{ w('ready') }}</h2>
        <a v-if="profileDomain" class="block text-primary underline" :href="'https://' + profileDomain" target="_blank" rel="noopener">{{ profileDomain }} ↗</a>
        <Button as-child><RouterLink to="/reseller">{{ t('resellerConsole.nav.dashboard') }}</RouterLink></Button>
      </section>
    </template>
    <Button v-else variant="outline" @click="refresh()">{{ t('orders.filters.refresh') }}</Button>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { resellerAPI, type ResellerManagementSnapshotData } from '../../api'
import { Button } from '@/components/ui/button'
import ResellerSiteConfigPanel from '../../components/reseller/ResellerSiteConfigPanel.vue'
import ResellerProductSettingsPanel from '../personal/ResellerProductSettingsPanel.vue'
import ResellerDomains from './ResellerDomains.vue'
import { getOnboardingProgress } from '../../utils/resellerOnboarding'

const props = defineProps<{ snapshot: ResellerManagementSnapshotData }>()
const { t } = useI18n()
const w = (key: string) => t('storefrontSetup.' + key)
const labels = computed(() => [w('look'), w('products'), w('dns')])
const profileDomain = computed(() => props.snapshot.profile?.apply_domain || props.snapshot.domains.find(item => item.is_primary)?.domain)
const busy = ref(false)
const step = ref<number | null>(null)
const notice = ref('')
function selectStep(index: number) { step.value = index; notice.value = '' }
async function refresh(checkDomain = false) {
  busy.value = true
  try {
    const latest = checkDomain ? (await resellerAPI.managementProfile()).data.data : props.snapshot
    const progress = await getOnboardingProgress(latest)
    selectStep(!progress.appearance ? 0 : !progress.products ? 1 : !progress.domainReady ? 2 : 3)
    if (checkDomain && step.value === 2) notice.value = w('wait')
  } catch { notice.value = w('error') }
  finally { busy.value = false }
}
async function checkProducts() {
  try {
    if ((await getOnboardingProgress(props.snapshot)).products) selectStep(2)
    else notice.value = w('needProduct')
  } catch { notice.value = w('error') }
}
onMounted(refresh)
</script>
