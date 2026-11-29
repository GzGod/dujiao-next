<template>
  <div class="space-y-5">
    <header>
      <p class="text-sm text-muted-foreground">{{ profileDomain }}</p>
      <h1 class="text-3xl font-bold">{{ w('title') }}</h1>
    </header>
    <div class="setup-grid"><section class="setup-panel"><nav class="setup-steps" :aria-label="w('title')">
      <Button v-for="(name, index) in labels" :key="name" :variant="step === index ? 'default' : 'outline'"
        :aria-current="step === index ? 'step' : undefined" @click="selectStep(index)">
        <span>{{ index + 1 }}</span> {{ name }}
      </Button>
    </nav>
    <p v-if="notice" role="status" class="text-sm text-foreground">{{ notice }}</p>
    <p v-if="busy">{{ t('resellerConsole.common.loading') }}</p>
    <template v-else-if="step !== null">
      <form v-if="step === 0" class="appearance" @submit.prevent="saveAppearance">
        <h2>{{ w('look') }}</h2>
        <label>{{ t('personalCenter.reseller.siteConfig.fields.siteName') }}<Input v-model.trim="name" required maxlength="120" /></label>
        <label>{{ t('resellerFrontend.color') }}</label>
        <div class="swatches"><button v-for="c in colors" :key="c" type="button" :aria-label="c" :aria-pressed="color===c" :style="{background:c}" @click="color=c">{{ color===c?'✓':'' }}</button><input type="color" v-model="color" :aria-label="t('resellerFrontend.color')" /><code>{{ color }}</code></div>
        <ResellerImageField v-model="logo" wide :label="t('personalCenter.reseller.siteConfig.fields.logo')" @uploading="logoBusy=$event" />
        <ResellerImageField v-model="icon" :label="t('personalCenter.reseller.siteConfig.fields.favicon')" :hint="t('personalCenter.reseller.siteConfig.faviconHint')" @uploading="iconBusy=$event" />
        <Button type="submit" :disabled="saving || logoBusy || iconBusy || !name">{{ t('personalCenter.reseller.siteConfig.save') }} →</Button>
      </form>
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
    <Button v-else variant="outline" @click="initialize">{{ t('orders.filters.refresh') }}</Button>
    </section><aside class="setup-preview" v-if="step !== null">
      <div class="preview-tab"><img :src="icon ? getImageUrl(icon) : '/favicon.svg'" alt="" />{{ name || profileDomain }}</div>
      <div class="preview-store" :style="{borderTopColor:color}">
        <img :src="logo ? getImageUrl(logo) : defaultLogo" :alt="name" /><h2>{{ name || profileDomain }}</h2><small>{{ profileDomain }}</small>
        <div v-for="row in previewProducts" :key="row.product.id" class="preview-product"><span>{{ getLocalizedText(row.product.title, locale) }}</span><b :style="{color}">{{ summarizeProductEffectivePrice(row) }}</b></div>
      </div>
    </aside></div>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { resellerAPI, type ResellerManagementSnapshotData } from '../../api'
import { Button } from '@/components/ui/button'
import ResellerImageField from '../../components/reseller/ResellerImageField.vue'
import { Input } from '@/components/ui/input'
import { getImageUrl } from '../../utils/image'
import { useTheme } from '../../utils/theme'
import { countListedSkus, summarizeProductEffectivePrice } from '../../utils/resellerProductSettings'
import type { ResellerSiteConfigData, ResellerProductSettingDetailData } from '../../api/types'

import ResellerProductSettingsPanel from '../personal/ResellerProductSettingsPanel.vue'
import ResellerDomains from './ResellerDomains.vue'
import { getOnboardingProgress } from '../../utils/resellerOnboarding'

const props = defineProps<{ snapshot: ResellerManagementSnapshotData }>()
import { getLocalizedText } from '../../utils/resellerSiteConfig'
const { t, locale } = useI18n()
const { theme } = useTheme()
const defaultLogo = computed(() => theme.value === 'dark' ? '/brand/xuegaoai-horizontal-dark-0333e3dc29.svg' : '/brand/xuegaoai-horizontal-04f33b87fb.svg')
const colors = ['#0071e3','#7946c7','#147a63','#a53c56','#e35724','#ad7100','#06889e','#484caa','#cc3985','#384350']
const name = ref(''), logo = ref(''), icon = ref(''), color = ref('#0071e3')
const saving = ref(false), logoBusy = ref(false), iconBusy = ref(false)
const previewProducts = ref<ResellerProductSettingDetailData[]>([])
async function loadPreview() {
  const result = await resellerAPI.productSettings({page:1,page_size:6})
  previewProducts.value = (result.data.data || []).filter((row: ResellerProductSettingDetailData) => row.product_setting?.is_listed !== false && countListedSkus(row)>0)
}
async function saveAppearance() {
  if (saving.value || logoBusy.value || iconBusy.value || !name.value) return
  saving.value = true
  try {
    const current: ResellerSiteConfigData | undefined = (await resellerAPI.siteConfig()).data.data?.config
    await resellerAPI.updateSiteConfig({...current,site_name:name.value,logo:logo.value,favicon:icon.value,
      theme:{...current?.theme,template:current?.theme?.template || 'inherit',primary_color:color.value}})
    selectStep(1)
  } catch { notice.value = t('personalCenter.common.saveFailed') }
  finally { saving.value = false }
}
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
    if ((await getOnboardingProgress(props.snapshot)).products) { selectStep(2); await loadPreview() }
    else notice.value = w('needProduct')
  } catch { notice.value = w('error') }
}
async function initialize() {
  try {
    const config = (await resellerAPI.siteConfig()).data.data?.config
    name.value = config?.site_name || ''
    logo.value = config?.logo || ''
    icon.value = config?.favicon || ''
    color.value = config?.theme?.primary_color || colors[0]!
  } catch { notice.value = w('error'); return }
  await refresh()
  await loadPreview().catch(() => {})
}
onMounted(initialize)
</script>

<style scoped>
.setup-grid{display:grid;grid-template-columns:minmax(0,1.06fr) minmax(0,.94fr);gap:28px;align-items:start}
.setup-panel,.setup-preview{overflow:hidden;min-width:0;border:1px solid var(--color-border);border-radius:20px;background:var(--color-card)}
.setup-steps,.preview-tab,.swatches,.preview-product{display:flex;align-items:center;gap:10px}
.setup-steps{flex-wrap:wrap;padding:14px;border-bottom:1px solid var(--color-border)}
.setup-steps button{background:transparent;color:var(--color-muted-foreground);border:0;box-shadow:none;padding:4px}
.setup-steps button[aria-current]{color:var(--color-foreground)}
.setup-steps span{border-radius:50%;background:var(--color-muted);min-width:24px;padding:2px}
.setup-steps [aria-current] span{background:var(--color-foreground);color:var(--color-background)}
.appearance,.preview-store{padding:clamp(16px,3vw,28px)}
.appearance{display:grid;gap:14px}.appearance label{display:grid;gap:6px}
h2{font-size:23px;font-weight:700}.swatches{flex-wrap:wrap}.swatches button,.swatches input{height:26px;width:26px;border-radius:50%;color:white}.appearance>button{justify-self:end;border-radius:999px}
.preview-tab{padding:12px 18px;font-size:12px;background:var(--color-muted)}.preview-tab img{width:16px;height:16px;object-fit:contain}
.preview-store{border-top:3px solid}.preview-store>img{max-width:150px;height:38px;object-fit:contain;margin-bottom:16px}.preview-product{justify-content:space-between;border-top:1px solid var(--color-border);margin-top:12px;padding-top:12px}
@media(max-width:860px){.setup-grid{grid-template-columns:minmax(0,1fr)}}
</style>
