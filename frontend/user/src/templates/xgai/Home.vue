<template>
  <div class="xhome">
    <AnnouncementModal v-if="resellerAnnouncement" v-model:visible="announcementVisible" :announcement="resellerAnnouncement" />
    <PartnerInvitation v-if="appStore.canAccessResellerConsole && hadSeenOnboardingOnLoad && !onboardingVisible" />
    <section class="xshop-intro x-container">
      <div><small class="x-eyebrow">{{ t('xgai.products.eyebrow') }}</small><h1>{{ t('xgai.shop.title') }}</h1><p>{{ t('xgai.shop.description') }}</p></div>
      <div class="xshop-intro__links">
        <button v-if="!appStore.isResellerOrigin" type="button" class="x-btn xshop-intro__guide" @click="openOnboarding">
          <Sparkles /> 选配引导
        </button>
        <a :href="appStore.redemptionUrl()" class="x-btn x-btn--primary">{{ t('xgai.nav.redeem') }} <ArrowUpRight /></a>
        <RouterLink :to="userAuthStore.isAuthenticated ? '/me/orders' : '/guest/orders'" class="x-btn">{{ t('xgai.shop.orders') }} <ArrowRight /></RouterLink>
      </div>
    </section>

    <!-- 两条业务线 -->
    <section class="xlines x-container" :aria-label="t('xgai.lines.aria')">
      <a href="#line-openai" class="xline xline--gpt" @click.prevent="scrollTo('line-openai')">
        <span class="xline__eyebrow">{{ t('xgai.lines.gptEyebrow') }}</span>
        <h2>{{ t('xgai.lines.gptTitle') }}</h2>
        <p>{{ t('xgai.lines.gptDesc') }}</p>
        <div class="xline__tags">
          <span v-for="tag in gptTags" :key="tag">{{ tag }}</span>
        </div>
        <span class="xline__cta">{{ t('xgai.lines.gptCta') }} <ArrowRight /></span>
      </a>
      <a href="#line-mac" class="xline xline--mac" @click.prevent="scrollTo('line-mac')">
        <span class="xline__eyebrow">{{ t('xgai.lines.macEyebrow') }}</span>
        <h2>{{ t('xgai.lines.macTitle') }}</h2>
        <p>{{ t('xgai.lines.macDesc') }}</p>
        <div class="xline__tags">
          <span v-for="tag in macTags" :key="tag">{{ tag }}</span>
        </div>
        <span class="xline__cta">{{ t('xgai.lines.macCta') }} <ArrowRight /></span>
      </a>
    </section>

    <!-- 首页 Banner（由后台 Banner 管理控制） -->
    <section v-if="activeBanner" class="x-container xbanner">
      <a
        v-if="bannerHref(activeBanner)"
        :href="bannerHref(activeBanner)"
        :target="activeBanner.open_in_new_tab ? '_blank' : undefined"
        :rel="activeBanner.open_in_new_tab ? 'noopener noreferrer' : undefined"
        class="xbanner__link"
        :aria-label="getLocalizedText(activeBanner.title) || activeBanner.name"
      >
        <img :src="getImageUrl(activeBanner.image)" :alt="getLocalizedText(activeBanner.title) || activeBanner.name" class="xbanner__img" />
      </a>
      <div v-else class="xbanner__link">
        <img :src="getImageUrl(activeBanner.image)" :alt="getLocalizedText(activeBanner.title) || activeBanner.name" class="xbanner__img" />
      </div>
      <div v-if="homeBanners.length > 1" class="xbanner__dots">
        <button
          v-for="(b, idx) in homeBanners"
          :key="b.id || idx"
          type="button"
          :class="{ 'is-active': idx === activeBannerIdx }"
          :aria-label="`Banner ${idx + 1}`"
          @click="activeBannerIdx = idx"
        />
      </div>
    </section>

    <!-- 商品 -->
    <section id="products" class="x-container x-section xprod">
      <div class="xprod__intro">
        <h2 class="x-h2">{{ t('xgai.products.title') }}</h2>
        <p class="x-lede">{{ t('xgai.products.lede') }}</p>
      </div>

      <div v-if="loading" class="xprod__grid">
        <div v-for="n in 6" :key="n" class="xprod__skeleton" />
      </div>
      <template v-else-if="productGroups.length">
        <div
          v-for="group in productGroups"
          :id="`line-${group.key}`"
          :key="group.key"
          class="xprod__group"
        >
          <h3 class="xprod__gtitle">{{ group.title }}</h3>
          <TransitionGroup tag="div" name="glass-cards" appear class="xprod__grid">
            <XgaiProductCard
              v-for="product in group.items"
              :key="product.id"
              :product="product"
              :featured="false"
              @open="goToProduct"
              @buy="openQuickBuy"
            />
          </TransitionGroup>
        </div>
      </template>
      <p v-else class="xprod__empty">{{ t('home.featured.empty') }}</p>

      <div class="xprod__help">
        <span>
          <b>{{ t('xgai.products.helpTitle') }}</b>
          {{ t('xgai.products.helpText') }}
        </span>
        <a href="#checker" class="x-link" @click.prevent="scrollTo('checker')">{{ t('xgai.products.helpCta') }} <ArrowUpRight /></a>
      </div>
    </section>

    <details class="xshop-help x-container"><summary>{{ t('xgai.shop.help') }}</summary>
    <!-- 账号检测 -->
    <section id="checker" class="xcheck">
      <div class="x-container xcheck__layout">
        <div class="xcheck__copy">
          <small class="x-eyebrow">{{ t('xgai.checker.eyebrow') }}</small>
          <h2 class="x-h2">{{ t('xgai.checker.titleLead') }}<br />{{ t('xgai.checker.titleTail') }}</h2>
          <p class="x-lede">{{ t('xgai.checker.lede') }}</p>
          <div class="xcheck__privacy">
            <ShieldCheck />
            <span>
              <b>{{ t('xgai.checker.privacyTitle') }}</b>
              <small>{{ t('xgai.checker.privacyText') }}</small>
            </span>
          </div>
          <ol class="xcheck__steps">
            <li>
              <span>1</span>
              <p>{{ t('xg.check.step1') }}
                <a :href="SESSION_URL" target="_blank" rel="noopener noreferrer">chatgpt.com/api/auth/session <ExternalLink /></a>
              </p>
            </li>
            <li><span>2</span><p>{{ t('xg.check.step2') }}</p></li>
          </ol>
        </div>

        <form class="xcheck__card x-glass" @submit.prevent="runCheck">
          <header>
            <span><i><ShieldCheck /></i><b>{{ t('xg.check.title') }}</b></span>
            <em><i /> {{ t('xgai.checker.local') }}</em>
          </header>

          <template v-if="result">
            <div class="xcheck__plan">
              <strong :class="{ 'is-paid': result.plan === 'plus' || result.plan === 'pro' }">{{ planLabel }}</strong>
              <span :class="{ 'is-bad': result.delinquent }">{{ result.delinquent ? t('xg.check.delinquent') : t('xg.check.normal') }}</span>
            </div>
            <p class="xcheck__verdict">{{ verdict }}</p>
            <dl class="xcheck__rows">
              <div><dt>{{ t('xg.check.fields.email') }}</dt><dd>{{ result.email ? maskEmail(result.email) : '—' }}</dd></div>
              <div><dt>{{ t('xg.check.fields.accountType') }}</dt><dd>{{ result.structure === 'workspace' ? t('xg.check.workspace') : t('xg.check.personal') }}</dd></div>
              <div><dt>{{ t('xg.check.fields.until') }}</dt><dd>{{ result.subscriptionUntil ? formatDate(result.subscriptionUntil) : t('xg.check.untilUnknown') }}</dd></div>
            </dl>
            <div class="xcheck__actions">
              <button v-if="suggestion" type="button" class="x-btn x-btn--primary" @click="goToProduct(suggestion.slug)">
                {{ t('xg.check.buy', { name: getLocalizedText(suggestion.title) }) }} <ArrowRight />
              </button>
              <button type="button" class="x-btn x-btn--ghost" @click="clearCheck">{{ t('xg.check.again') }}</button>
            </div>
          </template>

          <template v-else>
            <label for="xgai-session">{{ t('xg.check.inputLabel') }}</label>
            <textarea
              id="xgai-session"
              v-model="raw"
              spellcheck="false"
              autocomplete="off"
              :placeholder="t('xg.check.placeholder')"
              @input="error = ''"
              @keydown.meta.enter="runCheck"
              @keydown.ctrl.enter="runCheck"
            />
            <p v-if="error" class="xcheck__error" role="alert">{{ t(`xg.check.errors.${error}`) }}</p>
            <button type="submit" class="x-btn x-btn--primary x-btn--block">{{ t('xg.check.submit') }} <ArrowRight /></button>
          </template>

          <p class="xcheck__foot"><ShieldCheck /> {{ t('xgai.checker.foot') }}</p>
        </form>
      </div>
    </section>

    <!-- 流程 -->
    <section id="process" class="x-container x-section xflow">
      <div class="xflow__head">
        <small class="x-eyebrow">{{ t('xgai.process.eyebrow') }}</small>
        <h2 class="x-h2">{{ t('xgai.process.title') }}</h2>
        <p class="x-lede">{{ t('xgai.process.lede') }}</p>
      </div>
      <div class="xflow__grid">
        <article v-for="(step, index) in processSteps" :key="step.title">
          <span>{{ String(index + 1).padStart(2, '0') }}</span>
          <i><component :is="step.icon" /></i>
          <h3>{{ step.title }}</h3>
          <p v-if="index !== 2">{{ step.text }}</p>
          <div v-else class="xflow__delivery">
            <div><b>GPT</b><p>{{ t('xgai.process.gptDelivery') }}</p></div>
            <div><b>Mac</b><p>{{ t('xgai.process.macDelivery') }}</p></div>
          </div>
          <div v-if="index === 2" class="xflow__step-links">
            <a :href="appStore.redemptionUrl()" target="_blank" rel="noopener noreferrer">{{ t('xgai.process.startRedeem') }} ↗</a>
            <a v-if="supportUrl" :href="supportUrl" target="_blank" rel="noopener noreferrer">{{ t('xgai.process.support') }} ↗</a>
          </div>
          <div v-if="index === 3" class="xflow__step-links">
            <a :href="appStore.redemptionUrl('/progress')" target="_blank" rel="noopener noreferrer">{{ t('xgai.process.progress') }} ↗</a>
          </div>
        </article>
      </div>
      <aside class="xflow__help">
        <div>
          <h3>{{ t('xgai.process.helpTitle') }}</h3>
          <p>{{ t('xgai.process.helpText') }}</p>
        </div>
        <div class="xflow__actions">
          <a href="/guides/redeem">{{ t('xgai.process.guide') }}</a>
          <RouterLink :to="userAuthStore.isAuthenticated ? '/me/orders' : '/guest/orders'">{{ t('xgai.process.orders') }}</RouterLink>
          <a v-if="supportUrl" :href="supportUrl" target="_blank" rel="noopener noreferrer">{{ t('xgai.process.support') }}</a>
        </div>
      </aside>
    </section>

    <!-- 保障 -->
    <section class="xguard">
      <div class="x-container xguard__layout">
        <div class="xguard__copy">
          <small>{{ t('xgai.guard.eyebrow') }}</small>
          <h2>{{ t('xgai.guard.title') }}</h2>
          <p>{{ t('xgai.guard.lede') }}</p>
        </div>
        <div class="xguard__grid">
          <article v-for="item in guardItems" :key="item.title">
            <span><component :is="item.icon" /></span>
            <b>{{ item.title }}</b>
            <p>{{ item.text }}</p>
          </article>
        </div>
      </div>
    </section>

    </details>

    <StorefrontOnboarding
      v-if="!appStore.isResellerOrigin"
      v-model:visible="onboardingVisible"
      :products="products"
      @select-product="onOnboardingSelectProduct"
      @filter-category="onOnboardingFilter"
      @open-checker="onOnboardingChecker"
    />

    <ProductQuickBuy
      inline-checkout
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :source-element="quickBuySource"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import PartnerInvitation from './components/PartnerInvitation.vue'
import StorefrontOnboarding from './components/StorefrontOnboarding.vue'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import AnnouncementModal from '@/components/AnnouncementModal.vue'
import { useAnnouncement } from '@/composables/useAnnouncement'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ArrowRight, ArrowUpRight, ClipboardList, CreditCard, ExternalLink, ListChecks, PackageCheck,
  ScanSearch, ShieldCheck, Sparkles, Wallet,
} from 'lucide-vue-next'
import { bannerAPI, productAPI } from '../../api'
import { getImageUrl } from '../../utils/image'
import { useAppStore } from '../../stores/app'
import { useUserAuthStore } from '../../stores/userAuth'
import { useLocalized } from '../../composables/useProduct'
import { usePageSeo } from '../../composables/usePageSeo'
import ProductQuickBuy from '../../components/ProductQuickBuy.vue'
import XgaiProductCard from './components/XgaiProductCard.vue'
import './styles/glass-commerce.css'
import { storefrontGroup, sortByBrandThenPrice } from '../../utils/aiBrand'
import { maskEmail, parseChatgptSession, type PlanKind, type SessionCheckError, type SessionCheckResult } from '../../utils/chatgptSession'
import '../xgai/styles/xgai-home.css'

const SESSION_URL = 'https://chatgpt.com/api/auth/session'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const supportUrl = computed(() => {
  const c = appStore.config?.contact as { telegram?: string; support_url?: string } | undefined
  const raw = String(c?.telegram || c?.support_url || '').trim()
  if (raw) return raw
  return appStore.isResellerTenant ? '' : 'https://t.me/xuegaozhanshen'
})
const resellerAnnouncement = computed(() => appStore.isResellerTenant ? appStore.config?.announcement : undefined)
const announcementVisible = ref(false)
const { shouldShow } = useAnnouncement()
watch(() => resellerAnnouncement.value?.version, () => {
  announcementVisible.value = shouldShow(resellerAnnouncement.value)
}, { immediate: true })
const userAuthStore = useUserAuthStore()
const { getLocalizedText } = useLocalized()

usePageSeo({ title: () => t('xgai.seo.title'), description: () => t('xgai.seo.description'), canonicalPath: () => '/' })

// ---------- 商品 ----------
const products = ref<any[]>([])
const loading = ref(true)
const findByTitle = (pattern: RegExp) => products.value.filter(p => pattern.test(getLocalizedText(p.title))).sort((a,b) => Number(a.price_amount)-Number(b.price_amount))[0] || null
const groupTitle = (key: string, product: any) => {
  if (key === 'openai') return t('xgai.lines.gptTitle')
  if (key === 'mac') return t('xgai.lines.macTitle')
  return getLocalizedText(product?.category?.name) || t('xgai.products.other')
}
// 按业务线分组：ChatGPT 代充在前，Mac mini 租赁在后
const productGroups = computed(() => {
  const groups: Array<{ key: string; title: string; items: any[] }> = []
  const index = new Map<string, number>()
  for (const product of sortByBrandThenPrice(products.value)) {
    const key = String(storefrontGroup(product) || 'other')
    let group = groups[index.get(key) ?? -1]
    if (!group) {
      group = { key, title: groupTitle(key, product), items: [] }
      index.set(key, groups.length)
      groups.push(group)
    }
    group.items.push(product)
  }
  return groups
})
const gptTags = computed(() => t('xgai.lines.gptTags').split('·'))
const macTags = computed(() => t('xgai.lines.macTags').split('·'))
const processSteps = computed(() => [
  { icon: ListChecks, title: t('xgai.process.s1t'), text: t('xgai.process.s1') },
  { icon: ClipboardList, title: t('xgai.process.s2t'), text: t('xgai.process.s2') },
  { icon: CreditCard, title: t('xgai.process.s3t'), text: t('xgai.process.s3') },
  { icon: PackageCheck, title: t('xgai.process.s4t'), text: t('xgai.process.s4') },
])
const guardItems = computed(() => [
  { icon: Wallet, title: t('xgai.guard.payTitle'), text: t('xgai.guard.payText') },
  { icon: ClipboardList, title: t('xgai.guard.trackTitle'), text: t('xgai.guard.trackText') },
  { icon: ScanSearch, title: t('xgai.guard.localTitle'), text: t('xgai.guard.localText') },
])

// ---------- 账号检测（本地解析，复用 utils/chatgptSession） ----------
const raw = ref('')
const result = ref<SessionCheckResult | null>(null)
const error = ref<SessionCheckError | ''>('')
const runCheck = () => {
  const outcome = parseChatgptSession(raw.value)
  if (outcome.ok) {
    result.value = outcome.result
    error.value = ''
    raw.value = ''
  } else {
    result.value = null
    error.value = outcome.error
  }
}
const clearCheck = () => {
  raw.value = ''
  result.value = null
  error.value = ''
}
const planLabel = computed(() => {
  if (!result.value) return ''
  if (result.value.plan === 'unknown') return result.value.planRaw || t('xg.check.plans.unknown')
  return t(`xg.check.plans.${result.value.plan}`)
})
const verdict = computed(() => {
  if (!result.value) return ''
  return result.value.delinquent ? t('xg.check.verdicts.delinquent') : t(`xg.check.verdicts.${result.value.plan}`)
})
const suggestPattern: Record<PlanKind, RegExp | null> = {
  free: /gpt\s*plus/i, go: /gpt\s*plus/i, plus: /gpt\s*pro/i, pro: /gpt\s*pro/i,
  team: null, enterprise: null, edu: null, unknown: null,
}
const suggestion = computed(() => {
  if (!result.value || result.value.delinquent) return null
  const pattern = suggestPattern[result.value.plan]
  return pattern ? findByTitle(pattern) : null
})
const formatDate = (iso: string) =>
  new Date(iso).toLocaleString(appStore.locale, { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })

// ---------- 交互 & Onboarding ----------
const ONBOARDING_SEEN_KEY = 'xgai-onboarding-done-v1'
const onboardingVisible = ref(false)
const hadSeenOnboardingOnLoad = ref(true)
const openOnboarding = () => {
  onboardingVisible.value = true
}
const onOnboardingSelectProduct = async (product: any) => {
  await nextTick()
  openQuickBuy(product)
}
const onOnboardingFilter = (cat: 'all' | 'openai' | 'mac') => {
  scrollTo(cat === 'all' ? 'products' : `line-${cat}`)
}
const onOnboardingChecker = () => {
  scrollTo('checker')
}

const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)
const quickBuySource = ref<HTMLElement | undefined>()
const openQuickBuy = (product: any, source?: HTMLElement) => {
  quickBuySource.value = source
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}
const goToProduct = (slug: string) => {
  if (slug) router.push(`/products/${slug}`)
}
const scrollTo = (id: string) => {
  const target = document.getElementById(id)
  const disclosure = target?.closest('details')
  if (disclosure) disclosure.open = true
  target?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// ---------- Banner ----------
const homeBanners = ref<any[]>([])
const activeBannerIdx = ref(0)
const activeBanner = computed(() => homeBanners.value[activeBannerIdx.value] || null)
const bannerHref = (b: any) => {
  if (!b || b.link_type === 'none' || !b.link_value) return ''
  return String(b.link_value)
}

onMounted(async () => {
  if (!appStore.isResellerOrigin) {
    let seen = false
    try {
      seen = localStorage.getItem(ONBOARDING_SEEN_KEY) === '1'
    } catch { /* Storage is optional */ }
    if (!seen) {
      hadSeenOnboardingOnLoad.value = false
      onboardingVisible.value = true
    }
  }
  bannerAPI.list({ position: 'home_hero', limit: 10 }).then((res) => {
    const list = res.data?.data
    if (Array.isArray(list) && list.length > 0) {
      homeBanners.value = list
    }
  }).catch(() => {})
  try {
    const response = await productAPI.list({ page: 1, page_size: 50 })
    products.value = response.data.data || []
  } catch (err) {
    console.error('Failed to load products:', err)
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.xshop-intro{display:flex;align-items:center;justify-content:space-between;gap:24px;margin-top:24px;padding-block:28px;border-bottom:1px solid var(--x-line)}
.xshop-intro h1{font-size:28px;line-height:1.3;margin:8px 0;color:var(--x-ink);letter-spacing:-.025em}
.xshop-intro p{margin:0;color:var(--x-ink-3);font-size:14px;line-height:1.6}
.xshop-intro__links{display:flex;gap:12px;flex-shrink:0}.xshop-intro__links .x-btn{border:1px solid var(--x-line)}
.xshop-intro__guide{background:linear-gradient(135deg,rgba(0,113,227,.08),rgba(99,102,241,.11));color:var(--x-blue);border-color:rgba(0,113,227,.28) !important;box-shadow:0 4px 14px rgba(0,113,227,.08)}
.xshop-intro__guide:hover{background:linear-gradient(135deg,rgba(0,113,227,.14),rgba(99,102,241,.18));box-shadow:0 8px 20px rgba(0,113,227,.15);transform:translateY(-1px)}
.xbanner{margin-top:20px;position:relative}
.xbanner__link{display:block;border-radius:18px;overflow:hidden;border:1px solid var(--x-line);transition:border-color .25s,transform .25s}
.xbanner__link:hover{border-color:var(--x-blue)}
.xbanner__img{display:block;width:100%;height:auto;max-height:360px;object-fit:cover}
.xbanner__dots{display:flex;justify-content:center;gap:6px;margin-top:10px}
.xbanner__dots button{width:8px;height:8px;border-radius:999px;border:0;padding:0;background:var(--x-line);cursor:pointer;transition:width .2s,background .2s}
.xbanner__dots button.is-active{width:22px;background:var(--x-blue)}
.xhome .xprod{padding-block:24px 32px}.xhome .xprod__intro{margin-bottom:18px}.xhome .xprod__intro .x-h2{margin:0 0 6px}.xhome .xprod__intro .x-lede{margin:0}.xhome .xprod__group+.xprod__group{margin-top:28px}.xhome .xprod__gtitle{margin:0 0 12px;font-size:18px;line-height:1.4;color:var(--x-ink);letter-spacing:-.01em}.xhome .xprod__grid{grid-template-columns:repeat(4,minmax(0,1fr));gap:16px}
.xlines{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:18px}
.xline{position:relative;display:flex;flex-direction:column;gap:10px;padding:24px;border:1px solid var(--x-line);border-radius:var(--x-r-lg);background:var(--x-surface);color:inherit;text-decoration:none;overflow:hidden;transition:border-color .25s var(--x-ease),box-shadow .25s var(--x-ease),transform .25s var(--x-ease)}
.xline::before{content:"";position:absolute;inset:0 0 auto;height:3px;background:linear-gradient(90deg,var(--x-blue),rgba(0,113,227,0))}
.xline--mac::before{background:linear-gradient(90deg,#64748b,rgba(100,116,139,0))}
.xline:hover{border-color:var(--x-blue);box-shadow:0 12px 32px rgba(0,70,150,.10);transform:translateY(-2px)}
.xline__eyebrow{font-size:11px;font-weight:600;letter-spacing:.12em;color:var(--x-ink-3)}
.xline h2{margin:0;font-size:22px;line-height:1.3;letter-spacing:-.02em;color:var(--x-ink)}
.xline p{margin:0;color:var(--x-ink-3);font-size:14px;line-height:1.6}
.xline__tags{display:flex;flex-wrap:wrap;gap:8px}
.xline__tags span{padding:4px 10px;border-radius:var(--x-r-pill);background:var(--x-bg-alt);color:var(--x-ink-2);font-size:12px}
.xline__cta{display:inline-flex;align-items:center;gap:6px;margin-top:auto;padding-top:6px;color:var(--x-blue);font-size:14px;font-weight:600}
.xline__cta svg{width:16px;height:16px}
.xhome :deep(.xpc){height:340px;min-height:340px;padding:20px;background:var(--x-surface);box-shadow:none;transition:border-color .3s,box-shadow .3s}.xhome :deep(.xpc:hover){transform:none;box-shadow:none;border-color:var(--x-blue)}
.xhome :deep(.xpc--expanded){box-shadow:0 12px 32px rgba(0,70,150,.12);border-color:var(--x-blue)}.xhome :deep(.xpc__name b){font-size:16px;line-height:1.5;white-space:normal;overflow:visible;text-overflow:clip}.xhome :deep(.xpc__brand){align-items:flex-start;min-height:96px}.xhome :deep(.xpc__price strong){font-size:30px}
.xshop-help{padding-block:20px 40px}.xshop-help>summary{cursor:pointer;color:var(--x-ink-2);font-size:14px;padding:16px 0;border-top:1px solid var(--x-line)}
@media(max-width:1100px){.xhome .xprod__grid{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:760px){.xlines{grid-template-columns:1fr}.xshop-intro{align-items:flex-start;flex-direction:column;margin-top:8px;padding-block:20px}.xshop-intro h1{font-size:24px}.xhome .xprod__grid{grid-template-columns:repeat(2,minmax(0,1fr))}.xhome :deep(.xpc){padding:16px}.xshop-intro__links{flex-wrap:wrap}}
@media(max-width:440px){.xhome .xprod__grid{grid-template-columns:1fr}.xshop-intro h1{font-size:22px}}
</style>
