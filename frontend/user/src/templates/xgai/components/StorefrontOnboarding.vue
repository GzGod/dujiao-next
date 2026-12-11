<template>
  <Teleport to="body">
    <Transition name="xob-fade">
      <div
        v-if="visible"
        class="xob xgai-tokens"
        role="dialog"
        aria-modal="true"
        aria-labelledby="xob-title"
        @click.self="dismiss"
      >
        <div class="xob__card" :class="`xob__card--${activeAura}`">
          <!-- Dynamic ambient top aurora mesh -->
          <span class="xob__aurora" aria-hidden="true" />
          <span class="xob__top-beam" aria-hidden="true" />

          <!-- Refined Header: brand icon + 3-step visual pill stepper + skip/close -->
          <header class="xob__head">
            <div class="xob__head-left">
              <span class="xob__brand-dot">
                <img src="/favicon.svg" alt="" />
              </span>
              <ol class="xob__stepper" aria-label="引导步骤">
                <li
                  v-for="item in stepPills"
                  :key="item.num"
                  :class="{ 'is-active': step === item.num, 'is-done': step > item.num }"
                >
                  <span class="xob__step-num">
                    <Check v-if="step > item.num" />
                    <template v-else>{{ item.num }}</template>
                  </span>
                  <span class="xob__step-label">{{ item.label }}</span>
                </li>
              </ol>
            </div>

            <div class="xob__head-actions">
              <button type="button" class="xob__skip" @click="dismiss">跳过</button>
              <button type="button" class="xob__close" aria-label="关闭引导" @click="dismiss">
                <X />
              </button>
            </div>
          </header>

          <!-- Body -->
          <div class="xob__body">
            <Transition name="xob-step" mode="out-in">
              <!-- STEP 1: Two Flagship Visual Showcase Cards -->
              <section v-if="step === 1" key="step-1" class="xob__stage">
                <span class="xob__eyebrow">ONBOARDING · 2 步精准选配</span>
                <h2 id="xob-title">欢迎来到雪糕AI，你需要哪类服务？</h2>
                <p class="xob__sub">选一下你的目标，系统立刻为你匹配最合适的套餐或真机配置。</p>

                <div class="xob__tracks">
                  <!-- Card 1: ChatGPT 官方直充 (Fanned 3-card Q-version cover deck) -->
                  <button
                    type="button"
                    class="xob__track xob__track--gpt"
                    @pointermove="moveTrackSpot"
                    @pointerleave="resetTrackSpot"
                    @click="chooseTrack('chatgpt')"
                  >
                    <span class="xob__track-spot" aria-hidden="true" />
                    <div class="xob__visual xob__visual--gpt">
                      <div class="xob__deck" aria-hidden="true">
                        <img src="/images/products/gpt-plus-cover.jpg" alt="" class="xob__deck-card is-left" />
                        <img src="/images/products/gpt-pro-200-cover.jpg" alt="" class="xob__deck-card is-center" />
                        <img src="/images/products/gpt-pro-500-cover.jpg" alt="" class="xob__deck-card is-right" />
                      </div>
                      <span class="xob__float-pill"><i />¥50 起 · 自动秒充</span>
                    </div>

                    <div class="xob__track-body">
                      <h3>ChatGPT 官方直充</h3>
                      <p>直充到你自己的 ChatGPT 账号，免外币卡与密码，支持 Go / Plus / Pro 升级与实体接码。</p>
                      <div class="xob__micro-tags">
                        <span>自有号免密</span>
                        <span>5 档直充</span>
                        <span>升档 / 接码</span>
                      </div>
                      <div class="xob__track-cta">
                        <span>进入 ChatGPT 选配</span>
                        <ArrowRight />
                      </div>
                    </div>
                  </button>

                  <!-- Card 2: 独享 Mac mini 云真机 (Authentic 3D Mac mini Mascot Deck) -->
                  <button
                    type="button"
                    class="xob__track xob__track--mac"
                    @pointermove="moveTrackSpot"
                    @pointerleave="resetTrackSpot"
                    @click="chooseTrack('mac')"
                  >
                    <span class="xob__track-spot" aria-hidden="true" />
                    <div class="xob__visual xob__visual--mac">
                      <div class="xob__mac-deck" aria-hidden="true">
                        <div class="xob__mac-side is-left">
                          <small>MINI</small>
                          <b>M4 / M6</b>
                          <span>16GB 起</span>
                        </div>
                        <div class="xob__mac-hero">
                          <img src="/images/products/mac-mini-mascot.png" alt="" />
                        </div>
                        <div class="xob__mac-side is-right">
                          <small>STUDIO</small>
                          <b>Max / Ultra</b>
                          <span>64GB 起</span>
                        </div>
                      </div>
                      <span class="xob__float-pill is-mac">¥599/月起 · 物理真机</span>
                    </div>

                    <div class="xob__track-body">
                      <h3>独享 Mac mini 云真机</h3>
                      <p>柬埔寨机房物理真机独享，UU 远程随时直连，可选配满血开发环境，交付后开始计租。</p>
                      <div class="xob__micro-tags">
                        <span>物理真机</span>
                        <span>UU 远程直连</span>
                        <span>交付后计租</span>
                      </div>
                      <div class="xob__track-cta">
                        <span>进入 Mac 选配</span>
                        <ArrowRight />
                      </div>
                    </div>
                  </button>
                </div>

                <div class="xob__foot">
                  <button type="button" class="xob__text-link" @click="dismiss">
                    跳过引导，直接逛全部商品 <ArrowRight />
                  </button>
                </div>
              </section>

              <!-- STEP 2A: ChatGPT Scenarios with Real Q-version Thumbnails -->
              <section v-else-if="step === 2 && track === 'chatgpt'" key="step-2-gpt" class="xob__stage">
                <button type="button" class="xob__back" @click="step = 1">
                  <ArrowLeft /> 上一步
                </button>
                <span class="xob__eyebrow">CHATGPT · 场景匹配</span>
                <h2 id="xob-title">你平时怎么使用 ChatGPT？</h2>
                <p class="xob__sub">按使用频率与当前账号状态，为你精准匹配性价比最高的一档。</p>

                <div class="xob__list">
                  <button
                    v-for="item in gptScenarios"
                    :key="item.key"
                    type="button"
                    class="xob__choice"
                    :class="{ 'is-featured': item.popular }"
                    :style="{ '--choice-accent': item.accent }"
                    @click="chooseGptNeed(item.key)"
                  >
                    <div class="xob__choice-thumb">
                      <img :src="item.thumb" :alt="item.title" />
                    </div>
                    <div class="xob__choice-main">
                      <div class="xob__choice-title">
                        <b>{{ item.title }}</b>
                        <span v-if="item.badge" class="xob__tag" :class="{ 'is-hot': item.popular }">{{ item.badge }}</span>
                      </div>
                      <small>{{ item.desc }}</small>
                    </div>
                    <div class="xob__choice-right">
                      <strong>{{ item.price }}</strong>
                      <ArrowRight />
                    </div>
                  </button>
                </div>

                <div class="xob__foot">
                  <button type="button" class="xob__text-link" @click="goChecker">
                    不确定当前账号是什么套餐？先测一下账号 <ArrowRight />
                  </button>
                </div>
              </section>

              <!-- STEP 2B: Mac mini Scenarios with Hardware Chip Tiles -->
              <section v-else-if="step === 2 && track === 'mac'" key="step-2-mac" class="xob__stage">
                <button type="button" class="xob__back" @click="step = 1">
                  <ArrowLeft /> 上一步
                </button>
                <span class="xob__eyebrow">MAC MINI · 机型与配置匹配</span>
                <h2 id="xob-title">你需要哪种独享 Mac 方案？</h2>
                <p class="xob__sub">柬埔寨机房物理真机独享，支持 UU 远程随时直连，交付远程信息后才开始计租。</p>

                <div class="xob__list">
                  <button
                    v-for="item in macScenarios"
                    :key="item.key"
                    type="button"
                    class="xob__choice"
                    :class="{ 'is-featured': item.popular }"
                    :style="{ '--choice-accent': item.accent }"
                    @click="chooseMacNeed(item.key)"
                  >
                    <div class="xob__choice-mac-thumb" :class="`is-${item.key}`">
                      <img src="/images/products/mac-mini-mascot.png" alt="" />
                      <span>{{ item.chipLabel }}</span>
                    </div>
                    <div class="xob__choice-main">
                      <div class="xob__choice-title">
                        <b>{{ item.title }}</b>
                        <span v-if="item.badge" class="xob__tag" :class="{ 'is-hot': item.popular }">{{ item.badge }}</span>
                      </div>
                      <small>{{ item.desc }}</small>
                    </div>
                    <div class="xob__choice-right">
                      <strong>{{ item.price }}</strong>
                      <ArrowRight />
                    </div>
                  </button>
                </div>
              </section>

              <!-- STEP 3A: ChatGPT Flagship Recommendation -->
              <section v-else-if="step === 3 && track === 'chatgpt'" key="step-3-gpt" class="xob__stage">
                <button type="button" class="xob__back" @click="step = 2">
                  <ArrowLeft /> 重新选场景
                </button>
                <span class="xob__eyebrow">MATCHED PLAN · 为你匹配</span>
                <h2 id="xob-title">最适合你的 ChatGPT 方案</h2>

                <!-- Pro tier selector -->
                <div v-if="gptNeed === 'pro'" class="xob__switcher" role="group" aria-label="选择 Pro 档位">
                  <button
                    v-for="tier in proTierOptions"
                    :key="tier.key"
                    type="button"
                    :class="{ 'is-active': proTier === tier.key }"
                    @click="proTier = tier.key"
                  >
                    {{ tier.label }} · {{ tier.price }}
                  </button>
                </div>

                <div v-if="matchedGptProduct" class="xob__result" :class="`xob__result--${activeAura}`">
                  <span class="xob__result-beam" aria-hidden="true" />
                  <div class="xob__result-top">
                    <div class="xob__thumb">
                      <img v-if="gptThumb" :src="gptThumb" :alt="gptProductTitle" />
                      <span v-else>G</span>
                    </div>
                    <div class="xob__result-title">
                      <small>OPENAI · 官方直充</small>
                      <h3>{{ gptProductTitle }}</h3>
                      <p>{{ gptReasonText }}</p>
                    </div>
                    <div class="xob__mini-pass" :class="`is-${activeAura}`" aria-hidden="true">
                      <span class="xob__mini-pass-brand"><i />OPENAI</span>
                      <b>{{ gptPassLabel }}</b>
                    </div>
                  </div>

                  <div class="xob__result-price">
                    <div class="xob__price-num">
                      <strong :class="{ 'is-live': isGptLivePrice }">{{ gptPriceText }}</strong>
                      <span v-if="gptOfficial" class="xob__save">比官方省 ¥{{ gptOfficial.savingCny }}</span>
                    </div>
                    <div class="xob__trust-pills">
                      <span><CheckCircle2 /> 充到自有号</span>
                      <span><CheckCircle2 /> 免密码核销</span>
                      <span><CheckCircle2 /> USDT / USDC</span>
                    </div>
                  </div>

                  <div class="xob__cta-group">
                    <button type="button" class="x-btn xob__shimmer-cta" :class="`is-${activeAura}`" @click="confirmGptProduct">
                      <span>立即下单购买</span>
                      <ArrowRight />
                    </button>
                    <button type="button" class="x-btn x-btn--ghost" @click="viewAllChatGpt">
                      查看全部 ChatGPT 套餐
                    </button>
                  </div>
                </div>

                <div v-else class="xob__result">
                  <p class="xob__sub">正在匹配商品目录，你也可以直接浏览全部 ChatGPT 套餐。</p>
                  <div class="xob__cta-group">
                    <button type="button" class="x-btn x-btn--primary xob__primary-cta" @click="viewAllChatGpt">
                      查看全部 ChatGPT 套餐 <ArrowRight />
                    </button>
                  </div>
                </div>
              </section>

              <!-- STEP 3B: Mac mini Flagship Recommendation -->
              <section v-else-if="step === 3 && track === 'mac'" key="step-3-mac" class="xob__stage">
                <button type="button" class="xob__back" @click="step = 2">
                  <ArrowLeft /> 重新选场景
                </button>
                <span class="xob__eyebrow">MATCHED HARDWARE · 为你匹配</span>
                <h2 id="xob-title">为你推荐的独享 Mac 方案</h2>

                <div class="xob__switcher" role="group" aria-label="选择机型配置">
                  <button
                    v-for="opt in activeMacOptions"
                    :key="opt.key"
                    type="button"
                    :class="{ 'is-active': macVariant === opt.key }"
                    @click="macVariant = opt.key"
                  >
                    {{ opt.pill }}
                  </button>
                </div>

                <div class="xob__result xob__result--mac">
                  <span class="xob__result-beam" aria-hidden="true" />
                  <div class="xob__result-top">
                    <div class="xob__thumb xob__thumb--mac">
                      <img src="/images/products/mac-mini-mascot.png" alt="Mac mini" />
                    </div>
                    <div class="xob__result-title">
                      <small>{{ selectedMac.eyebrow }}</small>
                      <h3>{{ selectedMac.title }}</h3>
                      <p>{{ selectedMac.desc }}</p>
                    </div>
                    <div class="xob__mini-pass is-mac" aria-hidden="true">
                      <span class="xob__mini-pass-brand"><i />MAC MINI</span>
                      <b>{{ selectedMac.shortTag }}</b>
                    </div>
                  </div>

                  <div class="xob__result-price">
                    <div class="xob__price-num">
                      <strong>{{ selectedMac.price }}</strong>
                      <span class="xob__spec-pill">{{ selectedMac.spec }}</span>
                    </div>
                    <div class="xob__trust-pills">
                      <span><CheckCircle2 /> 物理真机独享</span>
                      <span><CheckCircle2 /> UU 远程低延迟直连</span>
                      <span><CheckCircle2 /> 交付后开始计租</span>
                    </div>
                  </div>

                  <div class="xob__cta-group">
                    <a
                      :href="selectedMac.url"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="x-btn xob__shimmer-cta is-mac"
                      @click="dismiss"
                    >
                      <span>前往选配并下单</span>
                      <ArrowUpRight />
                    </a>
                    <button type="button" class="x-btn x-btn--ghost" @click="dismiss">
                      先留在商城逛逛
                    </button>
                  </div>
                </div>
              </section>
            </Transition>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { ArrowLeft, ArrowRight, ArrowUpRight, Check, CheckCircle2, X } from 'lucide-vue-next'
import { useLocalized } from '../../../composables/useProduct'
import { getFirstImageUrl } from '../../../utils/image'
import { amountToCents, centsToAmount } from '../../../utils/money'
import { compareWithOfficial } from '../../../utils/officialPrice'

const SEEN_KEY = 'xgai-onboarding-done-v1'

type Track = 'chatgpt' | 'mac'
type GptNeed = 'go' | 'plus' | 'pro' | 'upgrade' | 'sms'
type ProTier = 'pro100' | 'pro200' | 'pro500'
type MacNeed = 'solo' | 'bundle' | 'pro'
type MacVariant = 'm4' | 'm6' | 'm6-max' | 'm6-ultra' | 'm5-pro' | 'studio-max' | 'studio-ultra'
type AuraKind = 'welcome' | 'go' | 'plus' | 'pro100' | 'pro200' | 'pro500' | 'upgrade' | 'sms' | 'mac'

const props = defineProps<{
  visible: boolean
  products: any[]
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
  'select-product': [product: any]
  'filter-category': [cat: 'all' | 'openai' | 'mac']
  'open-checker': []
}>()

const { getLocalizedText, siteCurrency } = useLocalized()

const step = ref<1 | 2 | 3>(1)
const track = ref<Track | null>(null)
const gptNeed = ref<GptNeed | null>(null)
const proTier = ref<ProTier>('pro200')
const macNeed = ref<MacNeed | null>(null)
const macVariant = ref<MacVariant>('m6')

const stepPills = [
  { num: 1 as const, label: '选方向' },
  { num: 2 as const, label: '选场景' },
  { num: 3 as const, label: '专属方案' },
]

const activeAura = computed<AuraKind>(() => {
  if (step.value === 1) return 'welcome'
  if (track.value === 'mac') return 'mac'
  if (step.value === 2) return 'plus'
  if (gptNeed.value === 'pro') return proTier.value
  return gptNeed.value || 'plus'
})

const moveTrackSpot = (e: PointerEvent) => {
  if (e.pointerType === 'touch') return
  const el = e.currentTarget as HTMLElement | null
  if (!el) return
  const r = el.getBoundingClientRect()
  el.style.setProperty('--mx', `${e.clientX - r.left}px`)
  el.style.setProperty('--my', `${e.clientY - r.top}px`)
}

const resetTrackSpot = (e: PointerEvent) => {
  const el = e.currentTarget as HTMLElement | null
  if (!el) return
  el.style.removeProperty('--mx')
  el.style.removeProperty('--my')
}

const markSeen = () => {
  try {
    localStorage.setItem(SEEN_KEY, '1')
  } catch { /* Storage is optional */ }
}

const dismiss = () => {
  markSeen()
  emit('update:visible', false)
}

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape' && props.visible) {
    e.preventDefault()
    dismiss()
  }
}

watch(
  () => props.visible,
  (open) => {
    if (open) {
      step.value = 1
      track.value = null
      gptNeed.value = null
      macNeed.value = null
      proTier.value = 'pro200'
      macVariant.value = 'm6'
      window.addEventListener('keydown', onKeydown)
    } else {
      window.removeEventListener('keydown', onKeydown)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})

const findBySlugOrTitle = (slug: string, fallbackPattern: RegExp) => {
  const bySlug = props.products.find((p) => String(p?.slug || '').toLowerCase() === slug)
  if (bySlug) return bySlug
  return props.products.find((p) => fallbackPattern.test(getLocalizedText(p?.title))) || null
}

const paidCentsOf = (p: any): number | null => {
  if (!p) return null
  const promo = amountToCents(p?.promotion_price_amount)
  const base = amountToCents(p?.price_amount)
  if (promo !== null && base !== null && promo < base) return promo
  return base
}

const formatPrice = (p: any, fallback: string) => {
  const cents = paidCentsOf(p)
  if (cents === null) return fallback
  if (cents <= 0) return '实时算价'
  const text = centsToAmount(cents)
  const clean = text.endsWith('.00') ? text.slice(0, -3) : text
  const sym = String(siteCurrency.value || 'CNY').toUpperCase() === 'CNY' ? '¥' : `${siteCurrency.value} `
  return `${sym}${clean}`
}

const productGo = computed(() => findBySlugOrTitle('gpt-go-monthly', /gpt\s*go/i))
const productPlus = computed(() => findBySlugOrTitle('gpt-plus-top-up', /gpt\s*plus/i))
const productPro100 = computed(() => findBySlugOrTitle('gpt-pro-100-top-up', /pro\s*100/i))
const productPro200 = computed(() => findBySlugOrTitle('gpt-pro-200-top-up', /pro\s*200/i))
const productPro500 = computed(() => findBySlugOrTitle('gpt-pro-500-top-up', /pro\s*500/i))
const productUpgrade = computed(() => findBySlugOrTitle('gpt-plan-upgrade', /套餐升级|upgrade/i))
const productSms = computed(() => findBySlugOrTitle('openai-us-physical-sms', /短信|接码|sms/i))

const thumbOf = (p: any, fallbackUrl: string) => getFirstImageUrl(p?.images) || fallbackUrl

const gptScenarios = computed<Array<{
  key: GptNeed
  title: string
  desc: string
  price: string
  thumb: string
  accent: string
  badge?: string
  popular?: boolean
}>>(() => [
  {
    key: 'go',
    title: '轻度体验 · 偶尔查资料/翻译',
    desc: '推荐 GPT Go（月付），入门门槛低，日常轻量问答够用',
    price: formatPrice(productGo.value, '¥50'),
    thumb: thumbOf(productGo.value, '/uploads/product/2026/12/gpt-go-cover.jpg'),
    accent: '#10b981',
  },
  {
    key: 'plus',
    title: '主力日常 · 学习/办公/写代码',
    desc: '推荐 GPT Plus（直充），性价比最高，全功能完整解锁',
    price: formatPrice(productPlus.value, '¥119'),
    thumb: thumbOf(productPlus.value, '/images/products/gpt-plus-cover.jpg'),
    accent: '#0071e3',
    badge: '最多人选',
    popular: true,
  },
  {
    key: 'pro',
    title: '重度开发 · 高频推理/Agent',
    desc: '推荐 GPT Pro 100 / 200 / 500，高倍算力不中断',
    price: `${formatPrice(productPro100.value, '¥650')} 起`,
    thumb: thumbOf(productPro200.value, '/images/products/gpt-pro-200-cover.jpg'),
    accent: '#7c3aed',
    badge: '5× ~ 顶配',
  },
  {
    key: 'upgrade',
    title: '已有会员 · 补差价直接升档',
    desc: '推荐套餐差价升级，原号聊天记录与配置无损保留',
    price: '实时算价',
    thumb: thumbOf(productUpgrade.value, '/images/products/gpt-plan-upgrade-cover.jpg'),
    accent: '#0ea5e9',
  },
  {
    key: 'sms',
    title: '注册/风控 · 需要美国实体号验证',
    desc: '推荐 OpenAI 美国实体卡短信接码，无效可退款',
    price: formatPrice(productSms.value, '¥10'),
    thumb: thumbOf(productSms.value, '/uploads/product/2026/12/openai-us-sms-cover-v2.jpg'),
    accent: '#f43f5e',
  },
])

const macScenarios = [
  {
    key: 'solo' as const,
    chipLabel: 'M4 / M6',
    accent: '#64748b',
    title: '只要纯净独享真机（自己登号）',
    desc: 'Mac mini M4 / M6 单机月租，16GB · 256GB，UU 远程直连',
    price: '¥599 / 699 起',
  },
  {
    key: 'bundle' as const,
    chipLabel: 'MAX',
    accent: '#0071e3',
    title: '真机 + 满血开发套装（一机一号防风控）',
    desc: 'Mac mini M6 + Claude Max / Ultra，支持加购封号质保',
    price: '¥1,698 起',
    badge: '最受欢迎',
    popular: true,
  },
  {
    key: 'pro' as const,
    chipLabel: 'STUDIO',
    accent: '#6366f1',
    title: '专业算力 · 多开编译/本地模型',
    desc: 'Mac mini M5 Pro / Mac Studio Max & Ultra，最高 64GB · 1TB',
    price: '¥1,199 ~ ¥3,499',
  },
]

const proTierOptions = computed<Array<{ key: ProTier; label: string; price: string }>>(() => [
  { key: 'pro100', label: 'Pro 100', price: formatPrice(productPro100.value, '¥650') },
  { key: 'pro200', label: 'Pro 200', price: formatPrice(productPro200.value, '¥1070') },
  { key: 'pro500', label: 'Pro 500', price: formatPrice(productPro500.value, '¥3200') },
])

const matchedGptProduct = computed(() => {
  switch (gptNeed.value) {
    case 'go': return productGo.value
    case 'plus': return productPlus.value
    case 'pro':
      if (proTier.value === 'pro100') return productPro100.value
      if (proTier.value === 'pro500') return productPro500.value
      return productPro200.value
    case 'upgrade': return productUpgrade.value
    case 'sms': return productSms.value
    default: return productPlus.value
  }
})

const gptPassLabel = computed(() => {
  if (gptNeed.value === 'go') return 'Go 月卡'
  if (gptNeed.value === 'plus') return 'Plus 月卡'
  if (gptNeed.value === 'pro') {
    return proTier.value === 'pro500' ? 'Pro 500' : proTier.value === 'pro100' ? 'Pro 100' : 'Pro 200'
  }
  if (gptNeed.value === 'upgrade') return '套餐升级'
  if (gptNeed.value === 'sms') return '实体接码'
  return 'Plus 月卡'
})

const gptProductTitle = computed(() => getLocalizedText(matchedGptProduct.value?.title) || '')
const gptThumb = computed(() => getFirstImageUrl(matchedGptProduct.value?.images))
const isGptLivePrice = computed(() => {
  const cents = paidCentsOf(matchedGptProduct.value)
  return cents !== null && cents <= 0
})
const gptPriceText = computed(() => formatPrice(matchedGptProduct.value, ''))
const gptOfficial = computed(() => {
  if (!matchedGptProduct.value || String(siteCurrency.value || 'CNY').toUpperCase() !== 'CNY') return null
  const cents = paidCentsOf(matchedGptProduct.value)
  if (cents === null || cents <= 0) return null
  return compareWithOfficial(gptProductTitle.value, cents / 100)
})

const gptReasonText = computed(() => {
  switch (gptNeed.value) {
    case 'go': return '低门槛官方直充到你自己的账号，适合日常查询、翻译和轻度写作。'
    case 'plus': return '最受开发与学习用户欢迎的主力档位，完整解锁 Plus 官方全部权益。'
    case 'pro': return proTier.value === 'pro500'
      ? '顶级 25× 算力档位，适合超长推理、复杂重构与全天候 Agent 工作流。'
      : proTier.value === 'pro100'
        ? '5× 算力档位，高频写代码和日常多轮深度推理更从容。'
        : '20× 算力高性价比主力档位，大幅减少额度受限与等待中断。'
    case 'upgrade': return '根据现有订阅剩余价值实时计算差价，不浪费原有余额直接升级。'
    case 'sms': return '真实美国实体手机卡接码，专用于 OpenAI 注册与风控短信验证。'
    default: return '自有账号官方直充，安全稳定，订单进度随时可查。'
  }
})

interface MacOptionDetail {
  key: MacVariant
  pill: string
  shortTag: string
  eyebrow: string
  title: string
  spec: string
  price: string
  desc: string
  url: string
}

const MAC_OPTIONS_MAP: Record<MacNeed, MacOptionDetail[]> = {
  solo: [
    {
      key: 'm4',
      pill: 'M4 · ¥599/月',
      shortTag: 'M4 单机',
      eyebrow: '入门单机 · 只租机器',
      title: 'Mac mini M4 独享月租',
      spec: '16GB · 256GB · 3~5 天交付',
      price: '¥599 / 月',
      desc: '适合轻量日常开发与长期挂机需求，物理整机独享，登录你自己的账号。',
      url: 'https://mac.xuegaogx.cc/checkout?machine=m4&claude=none',
    },
    {
      key: 'm6',
      pill: 'M6 · ¥699/月',
      shortTag: 'M6 单机',
      eyebrow: '推荐单机 · 只租机器',
      title: 'Mac mini M6 独享月租',
      spec: '16GB · 256GB · 5~7 天交付',
      price: '¥699 / 月',
      desc: '新一代芯片仅多加 ¥100，响应速度与连续编译体验显著跃升。',
      url: 'https://mac.xuegaogx.cc/checkout?machine=m6&claude=none',
    },
  ],
  bundle: [
    {
      key: 'm6-max',
      pill: 'M6 + Max 5× · ¥1,798/月',
      shortTag: 'M6 + Max',
      eyebrow: '主力开发 · 机器 + 会员',
      title: 'Mac mini M6 + Claude Max（5×）',
      spec: '16GB · 256GB · 一机一号原生环境',
      price: '¥1,798 / 月',
      desc: '原生独立硬件环境防风控，支持按月加购封号质保（+¥369/月 质保一次）。',
      url: 'https://mac.xuegaogx.cc/checkout?machine=m6&claude=max',
    },
    {
      key: 'm6-ultra',
      pill: 'M6 + Ultra 20× · ¥2,848/月',
      shortTag: 'M6 + Ultra',
      eyebrow: '重度满血 · 机器 + 会员',
      title: 'Mac mini M6 + Claude Ultra（20×）',
      spec: '16GB · 256GB · 20× 满血额度',
      price: '¥2,848 / 月',
      desc: '重度 Agent 并发开发首选，支持加购封号质保（+¥729/月 质保一次）。',
      url: 'https://mac.xuegaogx.cc/checkout?machine=m6&claude=ultra',
    },
  ],
  pro: [
    {
      key: 'm5-pro',
      pill: 'M5 Pro · ¥1,199/月',
      shortTag: 'M5 Pro',
      eyebrow: '专业开发工作机',
      title: 'Mac mini M5 Pro 独享月租',
      spec: '24GB · 512GB · 5~7 天交付',
      price: '¥1,199 / 月',
      desc: '更大内存与高速 SSD，适合多开项目、容器服务与本地编译任务。',
      url: 'https://mac.xuegaogx.cc/#homeCfg',
    },
    {
      key: 'studio-max',
      pill: 'Studio Max · ¥1,799/月',
      shortTag: 'Studio Max',
      eyebrow: '高配算力工作站',
      title: 'Mac Studio M5 Max 独享月租',
      spec: '36GB · 512GB · 7~10 天交付',
      price: '¥1,799 / 月',
      desc: '高吞吐多核计算，适合重度算力、本地模型部署与团队共享开发。',
      url: 'https://mac.xuegaogx.cc/#homeCfg',
    },
    {
      key: 'studio-ultra',
      pill: 'Studio Ultra · ¥3,499/月',
      shortTag: 'Studio Ultra',
      eyebrow: '旗舰级工作站',
      title: 'Mac Studio M5 Ultra 独享月租',
      spec: '64GB · 1TB · 7~10 天交付',
      price: '¥3,499 / 月',
      desc: '64GB 大内存旗舰配置，轻松承载本地大模型与全天候高负载工作流。',
      url: 'https://mac.xuegaogx.cc/#homeCfg',
    },
  ],
}

const activeMacOptions = computed(() => MAC_OPTIONS_MAP[macNeed.value || 'bundle'])
const selectedMac = computed(() => {
  const list = activeMacOptions.value
  return list.find((item) => item.key === macVariant.value) || list[0]!
})

const chooseTrack = (selected: Track) => {
  track.value = selected
  step.value = 2
}

const chooseGptNeed = (need: GptNeed) => {
  gptNeed.value = need
  if (need === 'pro') proTier.value = 'pro200'
  step.value = 3
}

const chooseMacNeed = (need: MacNeed) => {
  macNeed.value = need
  macVariant.value = need === 'solo' ? 'm6' : need === 'bundle' ? 'm6-max' : 'm5-pro'
  step.value = 3
}

const confirmGptProduct = () => {
  const product = matchedGptProduct.value
  markSeen()
  emit('update:visible', false)
  if (product) emit('select-product', product)
}

const viewAllChatGpt = () => {
  markSeen()
  emit('update:visible', false)
  emit('filter-category', 'openai')
}

const goChecker = () => {
  markSeen()
  emit('update:visible', false)
  emit('open-checker')
}
</script>

<style scoped>
.xob {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: grid;
  place-items: center;
  padding: 16px;
  background: rgba(15, 23, 42, 0.48);
  backdrop-filter: blur(12px);
}

.xob__card {
  --aura-a: rgba(0, 113, 227, 0.16);
  --aura-b: rgba(56, 189, 248, 0.14);
  --beam-color: #0071e3;
  position: relative;
  width: min(700px, calc(100vw - 24px));
  max-height: calc(100dvh - 32px);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.85);
  border-radius: 26px;
  color: var(--x-ink);
  background: rgba(255, 255, 255, 0.9);
  box-shadow: 0 32px 90px rgba(15, 23, 42, 0.24), inset 0 1px 0 rgba(255, 255, 255, 0.98);
  backdrop-filter: saturate(180%) blur(28px);
}

.xob__card--go { --aura-a: rgba(16, 185, 129, 0.2); --aura-b: rgba(52, 211, 153, 0.14); --beam-color: #10b981; }
.xob__card--plus { --aura-a: rgba(0, 113, 227, 0.2); --aura-b: rgba(16, 185, 129, 0.15); --beam-color: #0071e3; }
.xob__card--pro100 { --aura-a: rgba(192, 38, 211, 0.2); --aura-b: rgba(232, 121, 249, 0.15); --beam-color: #c026d3; }
.xob__card--pro200 { --aura-a: rgba(99, 102, 241, 0.22); --aura-b: rgba(168, 85, 247, 0.16); --beam-color: #6366f1; }
.xob__card--pro500 { --aura-a: rgba(14, 165, 233, 0.24); --aura-b: rgba(99, 102, 241, 0.18); --beam-color: #0ea5e9; }
.xob__card--upgrade { --aura-a: rgba(14, 165, 233, 0.2); --aura-b: rgba(0, 113, 227, 0.16); --beam-color: #0ea5e9; }
.xob__card--sms { --aura-a: rgba(244, 63, 94, 0.18); --aura-b: rgba(59, 130, 246, 0.14); --beam-color: #f43f5e; }
.xob__card--mac { --aura-a: rgba(56, 189, 248, 0.18); --aura-b: rgba(100, 116, 139, 0.18); --beam-color: #38bdf8; }

.xob__aurora {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  background:
    radial-gradient(460px circle at 12% -10%, var(--aura-a), transparent 65%),
    radial-gradient(420px circle at 92% -6%, var(--aura-b), transparent 65%);
  transition: background 320ms ease;
}

.xob__top-beam {
  position: absolute;
  top: 0;
  left: 14%;
  right: 14%;
  height: 2px;
  border-radius: 0 0 6px 6px;
  background: linear-gradient(90deg, transparent, var(--beam-color), transparent);
  opacity: 0.78;
  pointer-events: none;
  z-index: 2;
}

.xob__head,
.xob__body {
  position: relative;
  z-index: 1;
}

.xob__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 16px 24px 14px;
  border-bottom: 1px solid var(--x-line);
}

.xob__head-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.xob__brand-dot {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  display: grid;
  place-items: center;
  background: var(--x-surface);
  border: 1px solid var(--x-line);
  box-shadow: 0 4px 12px rgba(0, 113, 227, 0.12);
  flex-shrink: 0;
}

.xob__brand-dot img {
  width: 18px;
  height: 18px;
  display: block;
}

.xob__stepper {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
  overflow-x: auto;
  scrollbar-width: none;
}

.xob__stepper::-webkit-scrollbar {
  display: none;
}

.xob__stepper li {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px 4px 6px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  color: var(--x-ink-4);
  background: rgba(0, 0, 0, 0.035);
  white-space: nowrap;
  transition: background-color 220ms var(--x-ease), color 220ms var(--x-ease);
}

.xob__stepper li.is-active {
  color: var(--x-blue);
  background: var(--x-blue-soft);
  box-shadow: inset 0 0 0 1px rgba(0, 113, 227, 0.22);
}

.xob__stepper li.is-done {
  color: var(--x-green);
  background: var(--x-green-soft);
}

.xob__step-num {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 11px;
  font-weight: 700;
  background: rgba(0, 0, 0, 0.08);
  color: inherit;
}

.xob__stepper li.is-active .xob__step-num {
  background: var(--x-blue);
  color: #fff;
  box-shadow: 0 0 10px rgba(0, 113, 227, 0.45);
}

.xob__stepper li.is-done .xob__step-num {
  background: var(--x-green);
  color: #fff;
}

.xob__step-num svg {
  width: 11px;
  height: 11px;
}

.xob__head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.xob__skip {
  border: 0;
  padding: 6px 10px;
  border-radius: 999px;
  background: transparent;
  color: var(--x-ink-3);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: color 160ms var(--x-ease), background-color 160ms var(--x-ease);
}

.xob__skip:hover {
  color: var(--x-ink);
  background: var(--x-bg-alt);
}

.xob__close {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  border: 1px solid var(--x-line);
  border-radius: 50%;
  background: var(--x-surface);
  color: var(--x-ink-2);
  cursor: pointer;
  transition: border-color 160ms var(--x-ease), color 160ms var(--x-ease);
}

.xob__close:hover {
  border-color: var(--x-blue);
  color: var(--x-blue);
}

.xob__close svg {
  width: 16px;
  height: 16px;
}

.xob__body {
  padding: 20px 24px 24px;
  overflow-y: auto;
}

.xob__eyebrow {
  display: block;
  margin-bottom: 5px;
  color: var(--x-blue);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.xob__stage h2 {
  margin: 0;
  font-size: 23px;
  font-weight: 740;
  line-height: 1.28;
  letter-spacing: -0.025em;
  color: var(--x-ink);
}

.xob__sub {
  margin: 5px 0 0;
  font-size: 13.5px;
  line-height: 1.6;
  color: var(--x-ink-3);
}

.xob__back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 10px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--x-ink-3);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.xob__back:hover {
  color: var(--x-blue);
}

.xob__back svg {
  width: 14px;
  height: 14px;
}

/* Step 1: Flagship Visual Showcase Cards */
.xob__tracks {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-top: 18px;
}

.xob__track {
  position: relative;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 0;
  border: 1px solid var(--x-line-strong);
  border-radius: 20px;
  background: var(--x-surface);
  text-align: left;
  cursor: pointer;
  box-shadow: 0 4px 16px rgba(15, 23, 42, 0.04);
  transition: border-color 220ms var(--x-ease), transform 220ms var(--x-ease), box-shadow 220ms var(--x-ease);
}

.xob__track:hover {
  border-color: var(--x-blue);
  transform: translateY(-3px);
  box-shadow: 0 18px 38px rgba(0, 113, 227, 0.14);
}

.xob__track-spot {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 3;
  opacity: 0;
  background: radial-gradient(240px circle at var(--mx, 50%) var(--my, 40%), rgba(0, 113, 227, 0.14), transparent 70%);
  transition: opacity 220ms ease;
}

.xob__track:hover .xob__track-spot {
  opacity: 1;
}

.xob__visual {
  position: relative;
  width: 100%;
  height: 134px;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 1px solid var(--x-line);
}

.xob__visual--gpt {
  background:
    radial-gradient(circle at 20% 20%, rgba(16, 185, 129, 0.22), transparent 55%),
    radial-gradient(circle at 85% 25%, rgba(99, 102, 241, 0.22), transparent 55%),
    linear-gradient(135deg, #eef6ff 0%, #f5f3ff 55%, #ecfdf5 100%);
}

.xob__deck {
  position: relative;
  width: 170px;
  height: 82px;
  margin-top: 24px;
}

.xob__deck-card {
  position: absolute;
  bottom: 2px;
  width: 66px;
  height: 66px;
  border-radius: 15px;
  object-fit: cover;
  border: 2px solid rgba(255, 255, 255, 0.92);
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.18);
  transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.xob__deck-card.is-left {
  left: 12px;
  z-index: 1;
  transform: rotate(-10deg) translateY(4px);
}

.xob__deck-card.is-center {
  left: 50px;
  z-index: 3;
  width: 72px;
  height: 72px;
  transform: translateY(-2px);
}

.xob__deck-card.is-right {
  right: 12px;
  z-index: 2;
  transform: rotate(10deg) translateY(4px);
}

.xob__track:hover .xob__deck-card.is-left {
  transform: rotate(-15deg) translate(-8px, 2px);
}

.xob__track:hover .xob__deck-card.is-center {
  transform: translateY(-6px) scale(1.05);
}

.xob__track:hover .xob__deck-card.is-right {
  transform: rotate(15deg) translate(8px, 2px);
}

/* Mac mini studio deck */
.xob__visual--mac {
  background:
    radial-gradient(circle at 22% 24%, rgba(220, 139, 107, 0.22), transparent 55%),
    radial-gradient(circle at 80% 78%, rgba(56, 189, 248, 0.26), transparent 58%),
    linear-gradient(145deg, #121722 0%, #1c2434 55%, #111622 100%);
  border-bottom-color: rgba(255, 255, 255, 0.08);
}

.xob__mac-deck {
  position: relative;
  width: 178px;
  height: 82px;
  margin-top: 24px;
}

.xob__mac-hero {
  position: absolute;
  left: 51px;
  bottom: 2px;
  z-index: 3;
  width: 76px;
  height: 76px;
  padding: 5px;
  border-radius: 17px;
  background: linear-gradient(160deg, #ffffff 0%, #f1f5f9 100%);
  border: 2px solid rgba(255, 255, 255, 0.95);
  box-shadow: 0 12px 28px rgba(2, 6, 23, 0.42);
  transform: translateY(-2px);
  transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.xob__mac-hero img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
}

.xob__mac-side {
  position: absolute;
  bottom: 4px;
  width: 64px;
  height: 64px;
  padding: 7px 6px;
  border-radius: 14px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 10px 22px rgba(2, 6, 23, 0.35);
  transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.xob__mac-side.is-left {
  left: 10px;
  z-index: 1;
  background: linear-gradient(155deg, rgba(51, 65, 85, 0.96), rgba(30, 41, 59, 0.98));
  transform: rotate(-10deg) translateY(4px);
}

.xob__mac-side.is-right {
  right: 10px;
  z-index: 2;
  background: linear-gradient(155deg, rgba(30, 64, 175, 0.9), rgba(67, 56, 202, 0.95));
  text-align: right;
  transform: rotate(10deg) translateY(4px);
}

.xob__mac-side small {
  font-size: 8.5px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: rgba(148, 163, 184, 0.95);
}

.xob__mac-side.is-right small {
  color: rgba(191, 219, 254, 0.95);
}

.xob__mac-side b {
  font-size: 11px;
  font-weight: 750;
  color: #fff;
  line-height: 1.1;
}

.xob__mac-side span {
  font-size: 9px;
  font-weight: 600;
  color: rgba(226, 232, 240, 0.85);
}

.xob__track:hover .xob__mac-side.is-left {
  transform: rotate(-15deg) translate(-8px, 2px);
}

.xob__track:hover .xob__mac-hero {
  transform: translateY(-6px) scale(1.05);
}

.xob__track:hover .xob__mac-side.is-right {
  transform: rotate(15deg) translate(8px, 2px);
}

.xob__float-pill {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 4;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  color: #0369a1;
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(255, 255, 255, 0.95);
  box-shadow: 0 4px 12px rgba(15, 23, 42, 0.1);
  backdrop-filter: blur(8px);
}

.xob__float-pill i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #10b981;
  box-shadow: 0 0 6px #10b981;
}

.xob__float-pill.is-mac {
  color: #e2e8f0;
  background: rgba(15, 23, 42, 0.72);
  border-color: rgba(255, 255, 255, 0.18);
}

.xob__track-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 16px 18px 18px;
}

.xob__track-body h3 {
  margin: 0;
  font-size: 17px;
  font-weight: 720;
  color: var(--x-ink);
  letter-spacing: -0.02em;
}

.xob__track-body p {
  margin: 6px 0 12px;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--x-ink-3);
  flex: 1;
}

.xob__micro-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-bottom: 14px;
}

.xob__micro-tags span {
  padding: 3px 8px;
  border-radius: 7px;
  font-size: 11px;
  font-weight: 600;
  color: var(--x-ink-2);
  background: var(--x-bg);
  border: 1px solid var(--x-line);
}

.xob__track-cta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 9px 13px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 650;
  color: var(--x-blue);
  background: var(--x-blue-soft);
  transition: background-color 180ms var(--x-ease), color 180ms var(--x-ease);
}

.xob__track-cta svg {
  width: 15px;
  height: 15px;
  transition: transform 180ms var(--x-ease);
}

.xob__track:hover .xob__track-cta {
  background: var(--x-blue);
  color: #fff;
}

.xob__track:hover .xob__track-cta svg {
  transform: translateX(3px);
}

/* Step 2: Scenario List with Real Artwork Thumbnails & Chip Tiles */
.xob__list {
  display: grid;
  gap: 9px;
  margin-top: 16px;
}

.xob__choice {
  --choice-accent: #0071e3;
  position: relative;
  width: 100%;
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 11px 15px;
  border: 1px solid var(--x-line);
  border-radius: 16px;
  background: var(--x-surface);
  text-align: left;
  cursor: pointer;
  overflow: hidden;
  transition: border-color 180ms var(--x-ease), background-color 180ms var(--x-ease), transform 180ms var(--x-ease), box-shadow 180ms var(--x-ease);
}

.xob__choice::before {
  content: "";
  position: absolute;
  left: 0;
  top: 16%;
  bottom: 16%;
  width: 3px;
  border-radius: 0 4px 4px 0;
  background: var(--choice-accent);
  opacity: 0.38;
  transition: opacity 180ms ease, top 180ms ease, bottom 180ms ease;
}

.xob__choice:hover {
  border-color: var(--choice-accent);
  transform: translateY(-1px);
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.06);
}

.xob__choice:hover::before,
.xob__choice.is-featured::before {
  opacity: 1;
  top: 10%;
  bottom: 10%;
}

.xob__choice.is-featured {
  border-color: rgba(0, 113, 227, 0.36);
  background: linear-gradient(95deg, rgba(230, 242, 255, 0.65) 0%, var(--x-surface) 72%);
}

.xob__choice-thumb {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid var(--x-line);
  background: #fff;
  flex-shrink: 0;
}

.xob__choice-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 220ms var(--x-ease);
}

.xob__choice:hover .xob__choice-thumb img {
  transform: scale(1.06);
}

.xob__choice-mac-thumb {
  position: relative;
  width: 48px;
  height: 48px;
  padding: 2px 3px 13px;
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid var(--x-line);
  background: #fff;
  flex-shrink: 0;
  display: grid;
  place-items: center;
}

.xob__choice-mac-thumb img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
  transition: transform 220ms var(--x-ease);
}

.xob__choice:hover .xob__choice-mac-thumb img {
  transform: scale(1.06);
}

.xob__choice-mac-thumb span {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 13px;
  display: grid;
  place-items: center;
  font-size: 8.5px;
  font-weight: 750;
  letter-spacing: 0.04em;
  line-height: 1;
  color: #fff;
  background: #475569;
  white-space: nowrap;
}

.xob__choice-mac-thumb.is-bundle span {
  background: linear-gradient(90deg, #0071e3, #2563eb);
}

.xob__choice-mac-thumb.is-pro span {
  background: linear-gradient(90deg, #4338ca, #6366f1);
}

.xob__choice-main {
  min-width: 0;
  flex: 1;
}

.xob__choice-title {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.xob__choice-title b {
  font-size: 14.5px;
  font-weight: 680;
  color: var(--x-ink);
}

.xob__tag {
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(124, 58, 237, 0.12);
  color: #7c3aed;
  font-size: 10.5px;
  font-weight: 700;
}

.xob__tag.is-hot {
  background: linear-gradient(90deg, #0071e3, #2563eb);
  color: #fff;
}

.xob__choice-main small {
  display: block;
  margin-top: 3px;
  font-size: 12px;
  color: var(--x-ink-3);
  line-height: 1.45;
}

.xob__choice-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  color: var(--choice-accent);
}

.xob__choice-right strong {
  font-size: 14.5px;
  font-weight: 750;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.xob__choice-right svg {
  width: 15px;
  height: 15px;
  color: var(--x-ink-4);
  transition: transform 180ms var(--x-ease), color 180ms var(--x-ease);
}

.xob__choice:hover .xob__choice-right svg {
  color: var(--choice-accent);
  transform: translateX(3px);
}

/* Step 3: Variant Switcher & Flagship Result Showcase */
.xob__switcher {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 14px;
  padding: 4px;
  border-radius: 14px;
  border: 1px solid var(--x-line);
  background: var(--x-bg-alt);
}

.xob__switcher button {
  padding: 7px 14px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--x-ink-3);
  font-size: 12.5px;
  font-weight: 650;
  cursor: pointer;
  transition: background-color 160ms var(--x-ease), color 160ms var(--x-ease), box-shadow 160ms var(--x-ease);
}

.xob__switcher button:hover {
  color: var(--x-ink);
}

.xob__switcher button.is-active {
  background: var(--x-surface);
  color: var(--x-blue);
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.08);
}

.xob__result {
  --res-accent: #0071e3;
  --res-soft: rgba(0, 113, 227, 0.14);
  position: relative;
  overflow: hidden;
  margin-top: 14px;
  padding: 20px;
  border: 1px solid var(--x-line-strong);
  border-radius: 20px;
  background: radial-gradient(360px circle at 95% 0%, var(--res-soft), transparent 65%), var(--x-surface);
  box-shadow: 0 12px 32px rgba(15, 23, 42, 0.06);
}

.xob__result--go { --res-accent: #10b981; --res-soft: rgba(16, 185, 129, 0.15); }
.xob__result--plus { --res-accent: #0071e3; --res-soft: rgba(0, 113, 227, 0.15); }
.xob__result--pro100 { --res-accent: #c026d3; --res-soft: rgba(192, 38, 211, 0.15); }
.xob__result--pro200 { --res-accent: #6366f1; --res-soft: rgba(99, 102, 241, 0.18); }
.xob__result--pro500 { --res-accent: #0ea5e9; --res-soft: rgba(14, 165, 233, 0.18); }
.xob__result--mac { --res-accent: #0071e3; --res-soft: rgba(56, 189, 248, 0.14); }

.xob__result-beam {
  position: absolute;
  top: 0;
  left: 12%;
  right: 12%;
  height: 2px;
  border-radius: 0 0 4px 4px;
  background: linear-gradient(90deg, transparent, var(--res-accent), transparent);
}

.xob__result-top {
  display: flex;
  align-items: center;
  gap: 15px;
}

.xob__thumb {
  width: 82px;
  height: 82px;
  border-radius: 18px;
  overflow: hidden;
  border: 1px solid var(--x-line);
  background: #fff;
  box-shadow: 0 10px 24px var(--res-soft);
  flex-shrink: 0;
  display: grid;
  place-items: center;
  font-size: 26px;
  font-weight: 700;
  color: var(--x-ink);
}

.xob__thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.xob__thumb--mac {
  background: #fff;
  padding: 6px;
  border-color: var(--x-line);
}

.xob__thumb--mac img {
  object-fit: contain;
}

.xob__result-title {
  min-width: 0;
  flex: 1;
}

.xob__result-title small {
  display: block;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--x-ink-4);
}

.xob__result-title h3 {
  margin: 3px 0 0;
  font-size: 17.5px;
  font-weight: 730;
  color: var(--x-ink);
  line-height: 1.35;
}

.xob__result-title p {
  margin: 5px 0 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--x-ink-3);
}

/* Signature Mini Glass Pass Badge */
.xob__mini-pass {
  --mp-dot: #0071e3;
  --mp-glow: rgba(0, 113, 227, 0.22);
  flex: 0 0 auto;
  min-width: 104px;
  padding: 9px 12px;
  border-radius: 14px;
  border: 1px solid var(--x-line-strong);
  background: radial-gradient(circle at 85% 85%, var(--mp-glow), transparent 70%), rgba(255, 255, 255, 0.72);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.85), 0 4px 14px rgba(15, 23, 42, 0.08);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.xob__mini-pass.is-go { --mp-dot: #10b981; --mp-glow: rgba(16, 185, 129, 0.24); }
.xob__mini-pass.is-plus { --mp-dot: #0071e3; --mp-glow: rgba(0, 113, 227, 0.25); }
.xob__mini-pass.is-pro100 { --mp-dot: #c026d3; --mp-glow: rgba(192, 38, 211, 0.25); }
.xob__mini-pass.is-pro200 { --mp-dot: #6366f1; --mp-glow: rgba(99, 102, 241, 0.28); }
.xob__mini-pass.is-pro500 { --mp-dot: #0ea5e9; --mp-glow: rgba(14, 165, 233, 0.3); }
.xob__mini-pass.is-mac { --mp-dot: #38bdf8; --mp-glow: rgba(56, 189, 248, 0.26); }

.xob__mini-pass-brand {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--x-ink-3);
}

.xob__mini-pass-brand i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--mp-dot);
  box-shadow: 0 0 6px var(--mp-dot);
}

.xob__mini-pass b {
  font-size: 13.5px;
  font-weight: 750;
  color: var(--x-ink);
  white-space: nowrap;
}

.xob__result-price {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px 14px;
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--x-line);
}

.xob__price-num {
  display: flex;
  align-items: center;
  gap: 9px;
}

.xob__price-num strong {
  font-size: 32px;
  font-weight: 780;
  color: var(--res-accent);
  letter-spacing: -0.035em;
  line-height: 1;
}

.xob__price-num strong.is-live {
  font-size: 16px;
  padding: 5px 12px;
  border-radius: 999px;
  background: var(--x-blue-soft);
}

.xob__save {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 650;
  color: var(--x-green);
  background: var(--x-green-soft);
}

.xob__spec-pill {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  color: var(--x-ink-2);
  background: var(--x-bg-alt);
}

.xob__trust-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
}

.xob__trust-pills span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 550;
  color: var(--x-ink-2);
}

.xob__trust-pills svg {
  width: 13.5px;
  height: 13.5px;
  color: var(--res-accent);
}

.xob__cta-group {
  display: flex;
  gap: 10px;
  margin-top: 18px;
}

/* Shimmer Tier Gradient CTA */
.xob__shimmer-cta {
  position: relative;
  overflow: hidden;
  flex: 1;
  min-height: 46px;
  color: #fff;
  text-decoration: none;
  background: linear-gradient(100deg, #0071e3, #2563eb);
  box-shadow: 0 10px 26px -4px rgba(0, 113, 227, 0.45), inset 0 1px 0 rgba(255, 255, 255, 0.28);
}

.xob__shimmer-cta.is-go { background: linear-gradient(100deg, #059669, #10b981); box-shadow: 0 10px 26px -4px rgba(16, 185, 129, 0.48); }
.xob__shimmer-cta.is-pro100 { background: linear-gradient(100deg, #a21caf, #db2777); box-shadow: 0 10px 26px -4px rgba(192, 38, 211, 0.48); }
.xob__shimmer-cta.is-pro200 { background: linear-gradient(100deg, #4f46e5, #7c3aed); box-shadow: 0 10px 26px -4px rgba(99, 102, 241, 0.52); }
.xob__shimmer-cta.is-pro500 { background: linear-gradient(100deg, #0284c7, #4f46e5); box-shadow: 0 10px 26px -4px rgba(14, 165, 233, 0.52); }
.xob__shimmer-cta.is-mac { background: linear-gradient(100deg, #0071e3, #0ea5e9); box-shadow: 0 10px 26px -4px rgba(0, 113, 227, 0.48); }

.xob__shimmer-cta::before {
  content: "";
  position: absolute;
  top: 0;
  bottom: 0;
  left: -65%;
  width: 55%;
  background: linear-gradient(105deg, transparent 0%, rgba(255, 255, 255, 0.36) 50%, transparent 100%);
  transform: skewX(-18deg);
  transition: left 550ms ease;
}

.xob__shimmer-cta:hover::before {
  left: 135%;
}

.xob__shimmer-cta span,
.xob__shimmer-cta svg {
  position: relative;
  z-index: 1;
}

.xob__shimmer-cta svg {
  transition: transform 180ms var(--x-ease);
}

.xob__shimmer-cta:hover svg {
  transform: translateX(3px);
}

.xob__foot {
  display: flex;
  justify-content: center;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--x-line);
}

.xob__text-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 0;
  padding: 4px 8px;
  background: transparent;
  color: var(--x-ink-3);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.xob__text-link:hover {
  color: var(--x-blue);
}

.xob__text-link svg {
  width: 14px;
  height: 14px;
}

/* Transitions */
.xob-fade-enter-active,
.xob-fade-leave-active {
  transition: opacity 200ms var(--x-ease);
}

.xob-fade-enter-from,
.xob-fade-leave-to {
  opacity: 0;
}

.xob-step-enter-active,
.xob-step-leave-active {
  transition: opacity 150ms ease, transform 150ms ease;
}

.xob-step-enter-from {
  opacity: 0;
  transform: translateY(6px);
}

.xob-step-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

/* Mobile */
@media (max-width: 640px) {
  .xob {
    padding: 10px;
  }

  .xob__head {
    padding: 13px 16px 11px;
  }

  .xob__brand-dot,
  .xob__step-label {
    display: none;
  }

  .xob__stepper li {
    padding: 4px 7px;
  }

  .xob__body {
    padding: 16px 16px 18px;
  }

  .xob__stage h2 {
    font-size: 19.5px;
  }

  .xob__tracks {
    grid-template-columns: 1fr;
  }

  .xob__mini-pass {
    display: none;
  }

  .xob__cta-group {
    flex-direction: column;
  }
}
</style>

<style>
html.dark .xob {
  background: rgba(0, 0, 0, 0.72);
}

html.dark .xob .xob__card {
  background: rgba(16, 18, 24, 0.94);
  border-color: rgba(255, 255, 255, 0.14);
  box-shadow: 0 32px 90px rgba(0, 0, 0, 0.65), inset 0 1px 0 rgba(255, 255, 255, 0.08);
}

html.dark .xob .xob__brand-dot,
html.dark .xob .xob__close {
  background: #171b22;
  border-color: rgba(255, 255, 255, 0.14);
}

html.dark .xob .xob__stepper li {
  background: rgba(255, 255, 255, 0.06);
  color: var(--x-ink-3);
}

html.dark .xob .xob__stepper li.is-active {
  background: var(--x-blue-soft);
  color: var(--x-blue);
}

html.dark .xob .xob__stepper li.is-done {
  background: var(--x-green-soft);
  color: var(--x-green);
}

html.dark .xob .xob__track,
html.dark .xob .xob__choice,
html.dark .xob .xob__result {
  background: #13161d;
  border-color: rgba(255, 255, 255, 0.12);
}

html.dark .xob .xob__visual--gpt {
  background:
    radial-gradient(circle at 20% 20%, rgba(16, 185, 129, 0.2), transparent 55%),
    radial-gradient(circle at 85% 25%, rgba(99, 102, 241, 0.24), transparent 55%),
    linear-gradient(135deg, #111827 0%, #1e1b4b 55%, #064e3b 100%);
  border-bottom-color: rgba(255, 255, 255, 0.08);
}

html.dark .xob .xob__float-pill:not(.is-mac) {
  color: #7dd3fc;
  background: rgba(15, 23, 42, 0.85);
  border-color: rgba(255, 255, 255, 0.16);
}

html.dark .xob .xob__micro-tags span,
html.dark .xob .xob__spec-pill {
  background: rgba(255, 255, 255, 0.07);
  border-color: rgba(255, 255, 255, 0.12);
  color: var(--x-ink-2);
}

html.dark .xob .xob__choice.is-featured {
  background: linear-gradient(95deg, rgba(64, 156, 255, 0.16), #13161d 75%);
  border-color: rgba(64, 156, 255, 0.45);
}

html.dark .xob .xob__switcher {
  background: rgba(255, 255, 255, 0.05);
  border-color: rgba(255, 255, 255, 0.1);
}

html.dark .xob .xob__switcher button.is-active {
  background: #1f242f;
  color: #60a5fa;
}

html.dark .xob .xob__mini-pass {
  background: radial-gradient(circle at 85% 85%, var(--mp-glow), transparent 72%), rgba(255, 255, 255, 0.05);
  border-color: rgba(255, 255, 255, 0.14);
}

html.dark .xob .x-btn--ghost {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.16);
  color: var(--x-ink-2);
}

html.dark .xob .x-btn--ghost:hover {
  background: rgba(64, 156, 255, 0.16);
  border-color: rgba(64, 156, 255, 0.45);
  color: var(--x-blue);
}
</style>
