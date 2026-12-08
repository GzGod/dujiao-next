<template>
  <article ref="card" class="xpc" :class="[gptTier ? `xpc--tier-${gptTier}` : '', { 'xpc--featured': featured, 'xpc--disabled': soldOut }]" tabindex="0" :aria-label="title" @pointermove="moveLight" @pointerleave="onLeave" @mouseenter="onEnter" @focusin="glassActive=true" @focusout="leaveFocus" @keydown.enter.self="openPreview" @click="openPreview">
    <span v-if="gptTier" class="xpc__bg-fx" aria-hidden="true" />
    <canvas v-if="gptTier === 'pro200' || gptTier === 'pro500'" ref="bgCanvas" class="xpc__bg-canvas" aria-hidden="true" />
    <span v-if="gptTier" class="xpc__spot" aria-hidden="true" />
    <Transition v-else name="glass-light"><GlassSurface v-if="glassActive" :radius="20" :intensity=".42" /></Transition>
    <span v-if="featured" class="xpc__badge">{{ t('xgai.card.popular') }}</span>
    <div class="xpc__brand">
      <span class="xpc__icon" :class="[`xpc__icon--${brand}`, { 'xpc__icon--artwork': productArtworkUrl(product) }]">
        <svg v-if="gptTier === 'pro500'" class="xpc__rays" viewBox="0 0 120 120" aria-hidden="true">
          <g stroke="#38bdf8" stroke-width="1.8" stroke-dasharray="2 4.5" stroke-linecap="round">
            <line x1="60" y1="6" x2="60" y2="26"/><line x1="60" y1="94" x2="60" y2="114"/>
            <line x1="6" y1="60" x2="26" y2="60"/><line x1="94" y1="60" x2="114" y2="60"/>
            <line x1="22" y1="22" x2="36" y2="36"/><line x1="84" y1="84" x2="98" y2="98"/>
            <line x1="98" y1="22" x2="84" y2="36"/><line x1="36" y1="84" x2="22" y2="98"/>
          </g>
        </svg>
        <img v-if="logo" :src="logo" alt="" />
        <span v-else>{{ title.slice(0, 1) }}</span>
      </span>
      <span class="xpc__name">
        <small>{{ brandLabel }}</small>
        <b>{{ title }}</b>
      </span>
    </div>

    <div v-if="cardTags.length" class="xpc__tags">
      <span
        v-for="(tag, idx) in cardTags"
        :key="idx"
        class="xpc__tag"
        :class="{ 'xpc__tag--accent': tag.accent }"
      >{{ tag.text }}</span>
    </div>

    <div class="xpc__mid">
      <div class="xpc__mid-left">
        <div class="xpc__price">
          <strong><i>{{ symbol }}</i>{{ priceText }}</strong>
          <span v-if="originalText" class="xpc__was">{{ symbol }}{{ originalText }}</span>
        </div>
        <p v-if="official" class="xpc__save">{{ t('xgai.card.save', { amount: official.savingCny }) }}</p>
        <p v-else class="xpc__save xpc__save--muted">{{ stockText }}</p>
      </div>
      <div class="xpc__pass" :class="`xpc__pass--${passCard.theme}`" aria-hidden="true">
        <span class="xpc__pass-glow" />
        <div class="xpc__pass-info">
          <span class="xpc__pass-brand"><i class="xpc__pass-dot" />{{ passCard.eyebrow }}</span>
          <b class="xpc__pass-label">{{ passCard.label }}</b>
        </div>
        <span class="xpc__pass-emblem">
          <img v-if="passLogo" :src="passLogo" alt="" />
          <span v-else>{{ passCard.label.slice(0, 1) }}</span>
        </span>
      </div>
    </div>

    <div class="xpc__cta-wrap">
      <span v-if="gptTier === 'pro200' || gptTier === 'pro500'" class="xpc__cta-pulse" aria-hidden="true" />
      <canvas v-if="gptTier && gptTier !== 'go'" ref="elecCanvas" class="xpc__cta-electric" aria-hidden="true" />
      <button type="button" class="xpc__cta" :disabled="soldOut" @click.stop="openPreview">
        <canvas v-if="gptTier === 'pro200' || gptTier === 'pro500'" ref="btnCanvas" class="xpc__btn-canvas" aria-hidden="true" />
        <span class="xpc__cta-label">{{ soldOut ? t('xg.stock.out') : t('xgai.card.choose') }}</span>
        <ArrowRight class="xpc__cta-arrow" />
      </button>
    </div>
  </article>

</template>

<script setup lang="ts">
import { computed, ref, onBeforeUnmount } from 'vue'
import '../styles/glass-commerce.css'
import GlassSurface from './GlassSurface.vue'
import { useI18n } from 'vue-i18n'
import { ArrowRight } from 'lucide-vue-next'
import { useLocalized } from '../../../composables/useProduct'
import { getFirstImageUrl } from '../../../utils/image'
import { amountToCents, centsToAmount } from '../../../utils/money'
import { brandLogoUrl, detectAiBrand, productArtworkUrl } from '../../../utils/aiBrand'
import { compareWithOfficial } from '../../../utils/officialPrice'

const props = defineProps<{ product: any; featured?: boolean }>()
const emit = defineEmits<{ open: [slug: string]; buy: [product: any, source?: HTMLElement] }>()

const card = ref<HTMLElement | null>(null)
const btnCanvas = ref<HTMLCanvasElement | null>(null)
const elecCanvas = ref<HTMLCanvasElement | null>(null)
const bgCanvas = ref<HTMLCanvasElement | null>(null)
const glassActive=ref(false)
let pixelRaf = 0
let pixelHover = false
let pixelTiles: Array<{ x: number; y: number; size: number; color: string; phase: number; speed: number; maxAlpha: number }> = []
let elecRaf = 0
let elecHover = false
let bgRaf = 0
let bgHover = false

const gptTier = computed(() => {
  const s = title.value
  if (/pro\s*500/i.test(s)) return 'pro500'
  if (/pro\s*200/i.test(s)) return 'pro200'
  if (/pro\s*100/i.test(s)) return 'pro100'
  if (/gpt\s*plus/i.test(s)) return 'plus'
  if (/gpt\s*go/i.test(s)) return 'go'
  return ''
})

const passCard = computed(() => {
  const s = title.value
  switch (gptTier.value) {
    case 'go':
      return { theme: 'go', eyebrow: 'OPENAI', label: 'Go 月卡' }
    case 'plus':
      return { theme: 'plus', eyebrow: 'OPENAI', label: 'Plus 月卡' }
    case 'pro100':
      return { theme: 'pro100', eyebrow: 'OPENAI', label: 'Pro 100' }
    case 'pro200':
      return { theme: 'pro200', eyebrow: 'OPENAI', label: 'Pro 200' }
    case 'pro500':
      return { theme: 'pro500', eyebrow: 'OPENAI', label: 'Pro 500' }
  }
  if (/升级|upgrade/i.test(s)) return { theme: 'plus', eyebrow: 'OPENAI', label: '套餐升级' }
  if (/短信|接码|sms/i.test(s)) return { theme: 'go', eyebrow: 'OPENAI', label: '实体接码' }
  if (/claude/i.test(s)) {
    const label = /ultra/i.test(s) ? 'Ultra' : /max/i.test(s) ? 'Max 号' : /pro/i.test(s) ? 'Pro 号' : 'Claude'
    return { theme: 'claude', eyebrow: 'CLAUDE', label }
  }
  if (/gemini/i.test(s)) return { theme: 'gemini', eyebrow: 'GOOGLE', label: 'Gemini' }
  if (/ip|住宅/i.test(s)) return { theme: 'go', eyebrow: 'PROXY', label: '住宅 IP' }
  return { theme: 'slate', eyebrow: (brandLabel.value || 'AI').toUpperCase(), label: '会员卡' }
})

// Compliance: use custom original emblems instead of third-party registered trademark SVGs.
const passLogo = computed(() => {
  if (passCard.value.theme === 'claude') return '/images/brands/custom-claude-emblem.jpg'
  if (passCard.value.theme === 'gemini') return '/images/brands/custom-gemini-emblem.jpg'
  if (gptTier.value || passCard.value.eyebrow === 'OPENAI') return '/images/brands/custom-gpt-emblem.jpg'
  return logo.value
})

const cardTags = computed<Array<{ text: string; accent?: boolean }>>(() => {
  const s = title.value
  switch (gptTier.value) {
    case 'go':
      return [{ text: '体验首选' }, { text: '自动秒充', accent: true }, { text: '质保1个月' }]
    case 'plus':
      return [{ text: '官方 $20/月' }, { text: '自动秒充', accent: true }, { text: '独享直充' }]
    case 'pro100':
      return [{ text: '官方 $100/月' }, { text: '自动秒充', accent: true }, { text: '5倍额度' }]
    case 'pro200':
      return [{ text: '官方 $200/月' }, { text: '自动秒充', accent: true }, { text: '20倍额度' }]
    case 'pro500':
      return [{ text: '官方 $500/月' }, { text: '自动秒充', accent: true }, { text: '顶配算力' }]
  }
  if (/升级|upgrade/i.test(s)) return [{ text: '实时差价' }, { text: '自动办理', accent: true }, { text: '原号无损' }]
  if (/短信|接码|sms/i.test(s)) return [{ text: '美国实体卡' }, { text: '无效退款', accent: true }, { text: '实时收码' }]
  if (/claude/i.test(s)) return [{ text: '独享成品号' }, { text: '人工交付', accent: true }, { text: '质保首登' }]
  if (/gemini/i.test(s)) return [{ text: '官方会员' }, { text: '稳定独享', accent: true }, { text: '售后保障' }]
  if (/ip|住宅/i.test(s)) return [{ text: '美区住宅IP' }, { text: '独享纯净', accent: true }, { text: '按月续费' }]
  return []
})

const startBtnPixels = () => {
  if (gptTier.value !== 'pro200' && gptTier.value !== 'pro500') return
  const canvas = btnCanvas.value
  if (!canvas || !canvas.parentElement) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const r = canvas.parentElement.getBoundingClientRect()
  canvas.width = Math.max(1, Math.floor(r.width))
  canvas.height = Math.max(1, Math.floor(r.height))
  const is500 = gptTier.value === 'pro500'
  const palette = is500 ? ['#bae6fd', '#7dd3fc', '#ffffff', '#c7d2fe'] : ['#c7d2fe', '#e0e7ff', '#ffffff']
  pixelTiles = []
  const size = 4, gap = 2
  const cols = Math.ceil(canvas.width / (size + gap))
  const rows = Math.ceil(canvas.height / (size + gap))
  for (let row = 0; row < rows; row++) {
    for (let col = 0; col < cols; col++) {
      if (Math.random() < (is500 ? 0.36 : 0.22)) {
        pixelTiles.push({
          x: col * (size + gap) + 1,
          y: row * (size + gap) + 1,
          size,
          color: palette[Math.floor(Math.random() * palette.length)] || '#ffffff',
          phase: Math.random() * Math.PI * 2,
          speed: (is500 ? 0.14 : 0.08) + Math.random() * 0.1,
          maxAlpha: is500 ? 0.45 : 0.26,
        })
      }
    }
  }
  pixelHover = true
  const draw = () => {
    if (!pixelHover) return
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    for (const tile of pixelTiles) {
      tile.phase += tile.speed
      ctx.globalAlpha = Math.pow((Math.sin(tile.phase) + 1) / 2, 2) * tile.maxAlpha
      ctx.fillStyle = tile.color
      ctx.fillRect(tile.x, tile.y, tile.size, tile.size)
    }
    pixelRaf = requestAnimationFrame(draw)
  }
  cancelAnimationFrame(pixelRaf)
  draw()
}

const stopBtnPixels = () => {
  pixelHover = false
  cancelAnimationFrame(pixelRaf)
  const canvas = btnCanvas.value
  const ctx = canvas?.getContext('2d')
  if (canvas && ctx) ctx.clearRect(0, 0, canvas.width, canvas.height)
}

const pillPoint = (t: number, w: number, h: number, pad: number) => {
  const r = h / 2
  const straight = Math.max(0, w - h)
  const arcLen = Math.PI * r
  const perim = 2 * straight + 2 * arcLen
  let d = (((t % 1) + 1) % 1) * perim
  if (d < straight) return { x: pad + r + d, y: pad, nx: 0, ny: -1 }
  d -= straight
  if (d < arcLen) {
    const a = -Math.PI / 2 + (d / arcLen) * Math.PI
    return { x: pad + w - r + Math.cos(a) * r, y: pad + r + Math.sin(a) * r, nx: Math.cos(a), ny: Math.sin(a) }
  }
  d -= arcLen
  if (d < straight) return { x: pad + w - r - d, y: pad + h, nx: 0, ny: 1 }
  d -= straight
  const a = Math.PI / 2 + (d / arcLen) * Math.PI
  return { x: pad + r + Math.cos(a) * r, y: pad + r + Math.sin(a) * r, nx: Math.cos(a), ny: Math.sin(a) }
}

const startElectric = () => {
  const tier = gptTier.value
  if (!tier || tier === 'go') return
  const canvas = elecCanvas.value
  if (!canvas || !canvas.parentElement) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const pad = 12
  const rect = canvas.parentElement.getBoundingClientRect()
  const w = Math.max(40, rect.width)
  const h = Math.max(30, rect.height)
  canvas.width = Math.floor(w + pad * 2)
  canvas.height = Math.floor(h + pad * 2)

  const fallbackCfg = { color: '#10b981', bolts: 1, span: 0.22, speed: 0.008, jitter: 3.5 }
  const cfg: Record<string, { color: string; bolts: number; span: number; speed: number; jitter: number }> = {
    plus: fallbackCfg,
    pro100: { color: '#e879f9', bolts: 1, span: 0.28, speed: 0.012, jitter: 4.5 },
    pro200: { color: '#818cf8', bolts: 2, span: 0.26, speed: 0.016, jitter: 5.5 },
    pro500: { color: '#38bdf8', bolts: 3, span: 0.28, speed: 0.022, jitter: 7.0 },
  }
  const c = cfg[tier] ?? fallbackCfg
  let head = 0
  let lastDraw = 0
  elecHover = true

  const frame = (ts: number) => {
    if (!elecHover) return
    elecRaf = requestAnimationFrame(frame)
    if (ts - lastDraw < 48) return
    lastDraw = ts
    head = (head + c.speed) % 1
    ctx.clearRect(0, 0, canvas.width, canvas.height)

    for (let b = 0; b < c.bolts; b++) {
      const startT = (head + b / c.bolts) % 1
      const steps = 16
      const pts: Array<{ x: number; y: number }> = []
      for (let i = 0; i <= steps; i++) {
        const f = i / steps
        const p = pillPoint(startT + f * c.span, w, h, pad)
        const env = Math.sin(f * Math.PI)
        const j = (Math.random() - 0.5) * 2 * c.jitter * env
        pts.push({ x: p.x + p.nx * j, y: p.y + p.ny * j })
      }
      // Outer electric glow
      const first = pts[0]
      if (!first) continue
      ctx.save()
      ctx.beginPath()
      ctx.moveTo(first.x, first.y)
      for (let i = 1; i < pts.length; i++) {
        const pt = pts[i]
        if (pt) ctx.lineTo(pt.x, pt.y)
      }
      ctx.strokeStyle = c.color
      ctx.lineWidth = tier === 'pro500' ? 3.2 : 2.4
      ctx.shadowColor = c.color
      ctx.shadowBlur = tier === 'pro500' ? 12 : 8
      ctx.stroke()
      // White-hot core
      ctx.strokeStyle = '#ffffff'
      ctx.lineWidth = 1.1
      ctx.shadowBlur = 4
      ctx.stroke()
      ctx.restore()

      // Occasional tiny jumping spark off the arc
      if ((tier === 'pro200' || tier === 'pro500') && Math.random() < (tier === 'pro500' ? 0.65 : 0.35)) {
        const mid = pts[Math.floor(pts.length / 2)]
        if (mid) {
          ctx.save()
          ctx.beginPath()
          ctx.moveTo(mid.x, mid.y)
          ctx.lineTo(mid.x + (Math.random() - 0.5) * 14, mid.y + (Math.random() - 0.5) * 14)
          ctx.strokeStyle = '#e0f2fe'
          ctx.lineWidth = 1
          ctx.shadowColor = c.color
          ctx.shadowBlur = 6
          ctx.stroke()
          ctx.restore()
        }
      }
    }
  }
  cancelAnimationFrame(elecRaf)
  elecRaf = requestAnimationFrame(frame)
}

const stopElectric = () => {
  elecHover = false
  cancelAnimationFrame(elecRaf)
  const canvas = elecCanvas.value
  const ctx = canvas?.getContext('2d')
  if (canvas && ctx) ctx.clearRect(0, 0, canvas.width, canvas.height)
}

const startCardBg = () => {
  if (gptTier.value !== 'pro200' && gptTier.value !== 'pro500') return
  const canvas = bgCanvas.value
  if (!canvas || !card.value) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const r = card.value.getBoundingClientRect()
  canvas.width = Math.max(1, Math.floor(r.width))
  canvas.height = Math.max(1, Math.floor(r.height))
  const is500 = gptTier.value === 'pro500'
  const palette = is500 ? ['#38bdf8', '#818cf8', '#bae6fd'] : ['#6366f1', '#818cf8', '#a5b4fc']
  const stars = Array.from({ length: is500 ? 28 : 16 }, () => ({
    x: Math.random() * canvas.width,
    y: Math.random() * canvas.height,
    vy: -(0.25 + Math.random() * (is500 ? 0.65 : 0.4)),
    size: is500 ? 2 + Math.random() * 2.5 : 1.8 + Math.random() * 1.8,
    phase: Math.random() * Math.PI * 2,
    color: palette[Math.floor(Math.random() * palette.length)] || '#38bdf8',
  }))
  bgHover = true
  const draw = () => {
    if (!bgHover) return
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    for (const s of stars) {
      s.y += s.vy
      s.phase += 0.06
      if (s.y < -4) { s.y = canvas.height + 4; s.x = Math.random() * canvas.width }
      ctx.globalAlpha = ((Math.sin(s.phase) + 1) / 2) * (is500 ? 0.5 : 0.34)
      ctx.fillStyle = s.color
      ctx.fillRect(s.x, s.y, s.size, s.size)
    }
    bgRaf = requestAnimationFrame(draw)
  }
  cancelAnimationFrame(bgRaf)
  draw()
}

const stopCardBg = () => {
  bgHover = false
  cancelAnimationFrame(bgRaf)
  const canvas = bgCanvas.value
  const ctx = canvas?.getContext('2d')
  if (canvas && ctx) ctx.clearRect(0, 0, canvas.width, canvas.height)
}

const onEnter = () => { glassActive.value = true; startBtnPixels(); startElectric(); startCardBg() }
const onLeave = () => { glassActive.value = false; resetLight(); stopBtnPixels(); stopElectric(); stopCardBg() }
const leaveFocus=(event:FocusEvent)=>{
 if(card.value?.contains(event.relatedTarget as Node))return
 glassActive.value=false
 stopBtnPixels()
 stopElectric()
 stopCardBg()
}
const tiltByTier: Record<string, number> = { go: 2, plus: 3.5, pro100: 4.5, pro200: 5.5, pro500: 6.5 }
let lightFrame=0
const moveLight=(event:PointerEvent)=>{
 if(event.pointerType==='touch'||lightFrame)return
 const x=event.clientX,y=event.clientY
 lightFrame=requestAnimationFrame(()=>{
   lightFrame=0
   const el=card.value
   if(!el)return
   const r=el.getBoundingClientRect()
   const lx = x - r.left
   const ly = y - r.top
   el.style.setProperty('--glass-x',`${lx}px`)
   el.style.setProperty('--glass-y',`${ly}px`)
   const maxTilt = tiltByTier[gptTier.value] || 0
   if (maxTilt > 0) {
     const rx = ((0.5 - ly / r.height) * maxTilt).toFixed(2)
     const ry = ((lx / r.width - 0.5) * maxTilt).toFixed(2)
     el.style.transform = `perspective(900px) translateY(-5px) rotateX(${rx}deg) rotateY(${ry}deg)`
   }
 })
}
const resetLight=()=>{cancelAnimationFrame(lightFrame);lightFrame=0;const el=card.value;if(!el)return;el.style.removeProperty('--glass-x');el.style.removeProperty('--glass-y');el.style.removeProperty('transform')}
onBeforeUnmount(()=>{cancelAnimationFrame(lightFrame); stopBtnPixels(); stopElectric(); stopCardBg()})
const openPreview = () => {
  if (document.querySelector('dialog[open], [aria-modal="true"]')) return
  emit('buy', props.product, card.value || undefined)
}
const { t } = useI18n()
const { getLocalizedText, siteCurrency } = useLocalized()

const title = computed(() => getLocalizedText(props.product?.title) || '')
const brand = computed(() => detectAiBrand(props.product))
const brandLabel = computed(() => (brand.value === 'openai' ? 'OPENAI' : brand.value === 'grok' ? 'xAI' : getLocalizedText(props.product?.category?.name) || ''))
const logo = computed(() => productArtworkUrl(props.product) || brandLogoUrl(brand.value) || getFirstImageUrl(props.product?.images))
// 只用商品自带的简介；没有就用通用的交付说明，不编卖点
const soldOut = computed(() => Boolean(props.product?.is_sold_out || props.product?.stock_status === 'out_of_stock'))
const stockText = computed(() => (soldOut.value ? t('xg.stock.out') : t('xg.stock.in')))
const symbol = computed(() => (String(siteCurrency.value || 'CNY').toUpperCase() === 'CNY' ? '¥' : `${siteCurrency.value} `))

const fmt = (amount: any) => {
  const cents = amountToCents(amount)
  if (cents === null) return ''
  const text = centsToAmount(cents)
  return text.endsWith('.00') ? text.slice(0, -3) : text
}
const hasPromotion = computed(() => {
  const promo = amountToCents(props.product?.promotion_price_amount)
  const base = amountToCents(props.product?.price_amount)
  return promo !== null && base !== null && promo < base
})
const paidAmount = computed(() => {
  const skus = (props.product?.skus || []).filter((sku: any) => sku.is_active)
  if (skus.length) {
    const amounts = skus.map((sku: any) => {
      const candidates = [sku.price_amount, sku.member_price_amount, sku.promotion_price_amount]
        .map(amountToCents).filter((value: number | null): value is number => value !== null && value > 0)
      return candidates.length ? Math.min(...candidates) : null
    }).filter((value: number | null): value is number => value !== null)
    if (amounts.length) return centsToAmount(Math.min(...amounts))
  }
  return hasPromotion.value ? props.product?.promotion_price_amount : props.product?.price_amount
})
const priceText = computed(() => fmt(paidAmount.value))
const originalText = computed(() => (hasPromotion.value ? fmt(props.product?.price_amount) : ''))
// 官方价对比：只在确实更便宜时出现（规则见 utils/officialPrice）
const official = computed(() => (symbol.value === '¥' ? compareWithOfficial(title.value, Number(paidAmount.value)) : null))
</script>

<style scoped>
.xpc {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 340px;
  min-height: 340px;
  padding: 24px;
  border: 1px solid var(--x-line);
  border-radius: var(--x-r-lg);
  background: rgba(255, 255, 255, 0.88);
  box-shadow: var(--x-shadow-sm);
  cursor: pointer;
  transition: transform 320ms var(--x-ease), box-shadow 320ms var(--x-ease), border-color 320ms var(--x-ease);
  align-self: start;
}
.xpc:hover {
  border-color: rgba(0, 113, 227, 0.22);
  box-shadow: var(--x-shadow);
  transform: translateY(-4px);
}
.xpc--featured {
  border-color: rgba(0, 113, 227, 0.24);
  background: linear-gradient(180deg, rgba(246, 251, 255, 0.98), rgba(255, 255, 255, 0.95));
  box-shadow: 0 10px 34px rgba(0, 113, 227, 0.07), inset 0 0 0 1px rgba(0, 113, 227, 0.04);
}
.xpc--disabled { cursor: default; opacity: 0.7; }
.xpc--disabled:hover { transform: none; box-shadow: var(--x-shadow-sm); }

.xpc__badge {
  position: absolute;
  top: 16px;
  right: 16px;
  padding: 3px 10px;
  border-radius: var(--x-r-pill);
  color: #fff;
  background: var(--x-blue);
  font-size: 12px;
  font-weight: 600;
}

.xpc__brand {
  display: flex;
  align-items: center;
  gap: 12px;
}
.xpc__icon {
  width: 44px;
  height: 44px;
  display: grid;
  flex-shrink: 0;
  place-items: center;
  overflow: hidden;
  border: 1px solid var(--x-line);
  border-radius: 12px;
  background: #fff;
  color: var(--x-ink);
  font-weight: 700;
}
.xpc__icon img { width: 28px; height: 28px; object-fit: contain; }
.xpc__icon--artwork img { width: 100%; height: 100%; object-fit: cover; }
.xpc__icon--grok { background: #111; }
.xpc__icon--grok img { filter: invert(1); }
.xpc__name {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 2px;
}
.xpc__name small {
  color: var(--x-ink-4);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.xpc__name b {
  color: var(--x-ink);
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.02em;
  white-space: normal;
  overflow-wrap: anywhere;
  line-height: 1.5;
}

.xpc:focus-visible { border-color: var(--x-blue); outline: none; }

.xpc__price { flex: 0 0 auto; }
.xpc-preview .xpc__cta { flex: 0 0 auto; margin-top: 20px; }
.xpc-preview__description { flex: 1; min-height: 0; overflow-y: auto; margin-top: 10px; animation: xpc-content .45s .2s ease both; }
.xpc-paper__note { white-space: pre-wrap; overflow-wrap: anywhere; font-size: 15px; line-height: 1.85; color: var(--x-ink-2); }
.xpc-paper__content { color: var(--x-ink-2); font-size: 14px; line-height: 1.8; overflow-wrap: anywhere; }
.xpc-paper__content :deep(img) { max-width: 100%; height: auto; }
.xpc-paper__close { position: absolute; z-index: 2; top: 14px; right: 14px; display: grid; place-items: center; width: 32px; height: 32px; border: 1px solid var(--x-line); border-radius: 50%; background: var(--x-surface); color: inherit; cursor: pointer; animation: xpc-content .35s .3s ease both; }
.xpc-paper__close svg { width: 17px; height: 17px; }
.xpc-preview--closing .xpc-preview__description, .xpc-preview--closing .xpc-paper__close { animation: none; opacity: 0; transition: opacity .12s; }
@keyframes xpc-content { from { opacity: 0; } to { opacity: 1; } }
.xpc-preview--closing::backdrop { animation: xpc-backdrop-close .48s cubic-bezier(.22, 1, .36, 1) both; }
@keyframes xpc-backdrop { from { opacity: 0; } to { opacity: 1; } }
@keyframes xpc-backdrop-close { from { opacity: 1; } to { opacity: 0; } }
.xpc:focus-visible { border-color: var(--x-blue); outline: none; }
@media (prefers-reduced-motion: reduce) { .xpc, .xpc-preview::backdrop, .xpc-preview__description, .xpc-paper__close { animation: none; transition: none; } }

.xpc__tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 12px;
}
.xpc__tag {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 8px;
  border-radius: 7px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1;
  color: var(--x-ink-2);
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--x-line);
  white-space: nowrap;
}
.xpc__tag--accent {
  color: #60a5fa;
  background: rgba(59, 130, 246, 0.12);
  border-color: rgba(96, 165, 250, 0.3);
}
.xpc__mid {
  margin-top: auto;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 10px;
  padding-top: 10px;
}
.xpc__mid-left {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
}
.xpc__price {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 8px;
  margin-top: 0;
  padding-top: 0;
  border-top: none;
}
.xpc__pass {
  --pass-accent: #3b82f6;
  --pass-glow: rgba(59, 130, 246, 0.24);
  --pass-border: rgba(96, 165, 250, 0.35);
  position: relative;
  flex: 0 0 116px;
  height: 60px;
  border-radius: 13px;
  padding: 8px 9px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  overflow: hidden;
  background: linear-gradient(145deg, rgba(255, 255, 255, 0.055) 0%, rgba(255, 255, 255, 0.015) 100%);
  border: 1px solid var(--x-line);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.08), 0 4px 12px rgba(0, 0, 0, 0.22);
  transition: border-color 0.25s ease, transform 0.25s ease, box-shadow 0.25s ease;
}
.xpc:hover .xpc__pass {
  border-color: var(--pass-border);
  transform: translateY(-1px);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.14), 0 6px 18px var(--pass-glow);
}
.xpc__pass--go { --pass-accent: #34d399; --pass-glow: rgba(16, 185, 129, 0.22); --pass-border: rgba(52, 211, 153, 0.4); }
.xpc__pass--plus { --pass-accent: #60a5fa; --pass-glow: rgba(59, 130, 246, 0.26); --pass-border: rgba(96, 165, 250, 0.42); }
.xpc__pass--pro100 { --pass-accent: #818cf8; --pass-glow: rgba(99, 102, 241, 0.26); --pass-border: rgba(129, 140, 248, 0.45); }
.xpc__pass--pro200 { --pass-accent: #c084fc; --pass-glow: rgba(168, 85, 247, 0.28); --pass-border: rgba(192, 132, 252, 0.45); }
.xpc__pass--pro500 { --pass-accent: #38bdf8; --pass-glow: rgba(14, 165, 233, 0.30); --pass-border: rgba(56, 189, 248, 0.5); }
.xpc__pass--claude { --pass-accent: #fb923c; --pass-glow: rgba(249, 115, 22, 0.24); --pass-border: rgba(251, 146, 60, 0.42); }
.xpc__pass--gemini { --pass-accent: #60a5fa; --pass-glow: rgba(99, 102, 241, 0.24); --pass-border: rgba(129, 140, 248, 0.42); }
.xpc__pass--slate { --pass-accent: #94a3b8; --pass-glow: rgba(148, 163, 184, 0.18); --pass-border: rgba(148, 163, 184, 0.35); }
.xpc__pass-glow {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at 88% 85%, var(--pass-glow) 0%, transparent 72%);
  pointer-events: none;
}
.xpc__pass-info {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.xpc__pass-brand {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 8.5px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--x-ink-3);
  line-height: 1;
}
.xpc__pass-dot {
  width: 5px;
  height: 5px;
  border-radius: 999px;
  background: var(--pass-accent);
  box-shadow: 0 0 6px var(--pass-accent);
  flex-shrink: 0;
}
.xpc__pass-label {
  font-size: 12.5px;
  font-weight: 700;
  color: var(--x-ink);
  letter-spacing: -0.02em;
  line-height: 1.2;
  white-space: nowrap;
}
.xpc__pass-emblem {
  position: relative;
  z-index: 1;
  width: 28px;
  height: 28px;
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.xpc__pass-emblem img {
  width: 16px;
  height: 16px;
  object-fit: contain;
  opacity: 0.92;
}
.xpc__pass-emblem span {
  font-size: 11px;
  font-weight: 700;
  color: var(--pass-accent);
}
.xpc__price strong {
  color: var(--x-blue);
  font-size: 32px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.04em;
}
.xpc__price strong i {
  margin-right: 2px;
  font-size: 17px;
  font-style: normal;
  font-weight: 600;
}
.xpc__was {
  color: var(--x-ink-4);
  font-size: 14px;
  text-decoration: line-through;
}
.xpc__price del {
  color: var(--x-ink-4);
  font-size: 13px;
}
.xpc__save {
  align-self: flex-start;
  margin: 10px 0 0;
  padding: 2px 10px;
  border-radius: var(--x-r-pill);
  color: var(--x-green);
  background: var(--x-green-soft);
  font-size: 12px;
  font-weight: 600;
}
.xpc__save--muted {
  color: var(--x-ink-3);
  background: var(--x-bg);
}

.xpc__cta {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 42px;
  margin-top: auto;
  padding: 0 18px;
  border: 1px solid var(--x-line-strong);
  border-radius: var(--x-r-pill);
  color: var(--x-ink-2);
  background: transparent;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 180ms var(--x-ease), border-color 180ms var(--x-ease), color 180ms var(--x-ease);
}
.xpc__price + .xpc__save + .xpc__cta,
.xpc__save + .xpc__cta { margin-top: 20px; }
.xpc__cta svg { width: 15px; height: 15px; }
.xpc:hover .xpc__cta:not(:disabled),
.xpc--featured .xpc__cta:not(:disabled) {
  color: #fff;
  border-color: var(--x-blue);
  background: var(--x-blue);
}
.xpc__cta:disabled { cursor: not-allowed; }

/* ===== 5-Tier GPT Hover Motion Hierarchy ===== */
.xpc__cta-wrap {
  position: relative;
  margin-top: auto;
  width: 100%;
}
.xpc__save + .xpc__cta-wrap { margin-top: 20px; }
.xpc__cta {
  position: relative;
  overflow: hidden;
  width: 100%;
}
.xpc__cta-label, .xpc__cta-arrow { position: relative; z-index: 2; }
.xpc__cta-arrow { transition: transform 220ms var(--x-ease); }
.xpc__btn-canvas {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  z-index: 1;
  opacity: 0;
  transition: opacity 200ms ease;
}
.xpc__cta::before {
  content: "";
  position: absolute;
  top: 0; bottom: 0; left: -60%;
  width: 52%;
  background: linear-gradient(105deg, transparent 0%, rgba(255, 255, 255, 0.38) 50%, transparent 100%);
  transform: skewX(-18deg);
  opacity: 0;
  pointer-events: none;
  z-index: 1;
}
.xpc__cta-pulse {
  position: absolute;
  inset: 0;
  border-radius: var(--x-r-pill);
  border: 2px solid var(--tier-accent, #0ea5e9);
  opacity: 0;
  pointer-events: none;
}
.xpc__rays {
  position: absolute;
  left: 50%; top: 50%;
  width: 92px; height: 92px;
  transform: translate(-50%, -50%) scale(0.45);
  opacity: 0;
  pointer-events: none;
  transition: opacity 280ms ease, transform 380ms cubic-bezier(.22, 1, .36, 1);
  animation: xpc-galaxy-spin 8s linear infinite;
}
.xpc--tier-pro500:hover .xpc__rays { opacity: 0.9; transform: translate(-50%, -50%) scale(1); }

/* Tier tokens */
.xpc--tier-go { --tier-accent: #64748b; --tier-shadow: rgba(100, 116, 139, 0.25); --tier-spot: rgba(100, 116, 139, 0.14); }
.xpc--tier-plus { --tier-accent: #10b981; --tier-shadow: rgba(16, 185, 129, 0.34); --tier-spot: rgba(16, 185, 129, 0.18); }
.xpc--tier-pro100 { --tier-accent: #c026d3; --tier-shadow: rgba(192, 38, 211, 0.36); --tier-spot: rgba(192, 38, 211, 0.18); }
.xpc--tier-pro200 { --tier-accent: #6366f1; --tier-shadow: rgba(99, 102, 241, 0.4); --tier-spot: rgba(99, 102, 241, 0.22); }
.xpc--tier-pro500 { --tier-accent: #0ea5e9; --tier-shadow: rgba(14, 165, 233, 0.46); --tier-spot: rgba(14, 165, 233, 0.24); }

.xpc__bg-fx {
  position: absolute !important;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  z-index: 0 !important;
  opacity: 0;
  transition: opacity 320ms ease;
  background:
    radial-gradient(circle at 20% 20%, var(--tier-spot, rgba(14, 165, 233, 0.16)), transparent 55%),
    radial-gradient(circle at 80% 80%, var(--tier-spot, rgba(14, 165, 233, 0.14)), transparent 55%);
  background-size: 160% 160%;
}
.xpc__bg-canvas {
  position: absolute !important;
  inset: 0;
  width: 100%;
  height: 100%;
  border-radius: inherit;
  pointer-events: none;
  z-index: 0 !important;
  opacity: 0;
  transition: opacity 280ms ease;
}
.xpc--tier-go:hover .xpc__bg-fx,
.xpc--tier-plus:hover .xpc__bg-fx,
.xpc--tier-pro100:hover .xpc__bg-fx,
.xpc--tier-pro200:hover .xpc__bg-fx,
.xpc--tier-pro500:hover .xpc__bg-fx {
  opacity: 1;
  animation: xpc-aurora-drift 4.5s ease-in-out infinite alternate;
}
.xpc--tier-pro200:hover .xpc__bg-canvas,
.xpc--tier-pro500:hover .xpc__bg-canvas { opacity: 1; }
@keyframes xpc-aurora-drift {
  0% { background-position: 0% 0%; }
  100% { background-position: 100% 100%; }
}
.xpc__spot {
  position: absolute !important;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  z-index: 0 !important;
  opacity: 0;
  transition: opacity 240ms ease;
  background: radial-gradient(280px circle at var(--glass-x, 50%) var(--glass-y, 30%), var(--tier-spot, rgba(14, 165, 233, 0.18)), transparent 68%);
}
.xpc--tier-go::after,
.xpc--tier-plus::after,
.xpc--tier-pro100::after,
.xpc--tier-pro200::after,
.xpc--tier-pro500::after {
  content: "";
  position: absolute;
  left: 16%; right: 16%; top: 0;
  height: 2px;
  border-radius: 0 0 4px 4px;
  background: linear-gradient(90deg, transparent, var(--tier-accent), transparent);
  opacity: 0;
  transition: opacity 240ms ease, left 280ms ease, right 280ms ease;
  pointer-events: none;
  z-index: 2;
}
.xpc--tier-go:hover .xpc__spot,
.xpc--tier-plus:hover .xpc__spot,
.xpc--tier-pro100:hover .xpc__spot,
.xpc--tier-pro200:hover .xpc__spot,
.xpc--tier-pro500:hover .xpc__bg-fx {
  position: absolute !important;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  z-index: 0 !important;
  opacity: 0;
  transition: opacity 320ms ease;
  background:
    radial-gradient(circle at 20% 20%, var(--tier-spot, rgba(14, 165, 233, 0.16)), transparent 55%),
    radial-gradient(circle at 80% 80%, var(--tier-spot, rgba(14, 165, 233, 0.14)), transparent 55%);
  background-size: 160% 160%;
}
.xpc__bg-canvas {
  position: absolute !important;
  inset: 0;
  width: 100%;
  height: 100%;
  border-radius: inherit;
  pointer-events: none;
  z-index: 0 !important;
  opacity: 0;
  transition: opacity 280ms ease;
}
.xpc--tier-go:hover .xpc__bg-fx,
.xpc--tier-plus:hover .xpc__bg-fx,
.xpc--tier-pro100:hover .xpc__bg-fx,
.xpc--tier-pro200:hover .xpc__bg-fx,
.xpc--tier-pro500:hover .xpc__bg-fx {
  opacity: 1;
  animation: xpc-aurora-drift 4.5s ease-in-out infinite alternate;
}
.xpc--tier-pro200:hover .xpc__bg-canvas,
.xpc--tier-pro500:hover .xpc__bg-canvas { opacity: 1; }
@keyframes xpc-aurora-drift {
  0% { background-position: 0% 0%; }
  100% { background-position: 100% 100%; }
}
.xpc__spot { opacity: 1; }
.xpc--tier-go:hover::after,
.xpc--tier-plus:hover::after,
.xpc--tier-pro100:hover::after,
.xpc--tier-pro200:hover::after,
.xpc--tier-pro500:hover::after { opacity: 1; left: 8%; right: 8%; }
.xpc--tier-go:hover .xpc__icon,
.xpc--tier-plus:hover .xpc__icon,
.xpc--tier-pro100:hover .xpc__icon,
.xpc--tier-pro200:hover .xpc__icon,
.xpc--tier-pro500:hover .xpc__icon {
  transform: scale(1.06);
  box-shadow: 0 0 18px -2px var(--tier-shadow);
}

.xpc--tier-go:hover,
.xpc--tier-plus:hover,
.xpc--tier-pro100:hover,
.xpc--tier-pro200:hover,
.xpc--tier-pro500:hover {
  border-color: var(--tier-accent);
  box-shadow: 0 18px 38px -16px var(--tier-shadow);
}
.xpc--tier-plus:hover .xpc__price strong,
.xpc--tier-pro100:hover .xpc__price strong,
.xpc--tier-pro200:hover .xpc__price strong,
.xpc--tier-pro500:hover .xpc__price strong {
  color: var(--tier-accent);
}

/* LV.1 Go */
.xpc--tier-go:hover .xpc__cta:not(:disabled) {
  background: #334155;
  border-color: #334155;
  color: #fff;
}
.xpc--tier-go:hover .xpc__cta-arrow { transform: translateX(4px); }

/* LV.2 Plus */
.xpc--tier-plus:hover .xpc__cta:not(:disabled) {
  background: linear-gradient(90deg, #059669, #10b981);
  border-color: transparent;
  color: #fff;
  transform: scale(1.015);
  box-shadow: 0 8px 20px -6px rgba(16, 185, 129, 0.55);
}
.xpc--tier-plus:hover .xpc__cta::before { opacity: 1; animation: xpc-shimmer 1.5s ease-in-out infinite; }
.xpc--tier-plus:hover .xpc__cta-arrow { animation: xpc-arrow-nudge .85s ease-in-out infinite; }

/* LV.3 Pro 100 */
.xpc--tier-pro100:hover .xpc__cta:not(:disabled) {
  background: linear-gradient(90deg, #a21caf, #db2777);
  border-color: transparent;
  color: #fff;
  animation: xpc-btn-breathe 1.05s ease-in-out infinite;
  box-shadow: 0 10px 24px -6px rgba(217, 70, 239, 0.55);
}
.xpc--tier-pro100:hover .xpc__cta::before { opacity: 1; animation: xpc-shimmer 1.1s ease-in-out infinite; }
.xpc--tier-pro100:hover .xpc__cta-arrow { animation: xpc-arrow-rush .68s ease-in-out infinite; }

/* LV.4 Pro 200 */
.xpc--tier-pro200:hover .xpc__cta:not(:disabled) {
  background: linear-gradient(90deg, #4f46e5, #7c3aed);
  border-color: transparent;
  color: #fff;
  animation: xpc-btn-eager .8s ease-in-out infinite;
  box-shadow: 0 12px 28px -6px rgba(99, 102, 241, 0.6);
}
.xpc--tier-pro200:hover .xpc__btn-canvas { opacity: 1; }
.xpc--tier-pro200:hover .xpc__cta-pulse { animation: xpc-ring-out 1.2s cubic-bezier(0, .5, .5, 1) infinite; }
.xpc--tier-pro200:hover .xpc__cta-arrow { animation: xpc-arrow-rush .52s ease-in-out infinite; }

/* LV.5 Pro 500 */
.xpc--tier-pro500:hover .xpc__cta:not(:disabled) {
  background: linear-gradient(90deg, #0284c7, #4f46e5, #0ea5e9);
  background-size: 200% 100%;
  border-color: transparent;
  color: #fff;
  animation: xpc-btn-restless .58s ease-in-out infinite, xpc-grad-flow 2s linear infinite;
  box-shadow: 0 12px 30px -4px rgba(14, 165, 233, 0.65);
}
.xpc--tier-pro500:hover .xpc__btn-canvas { opacity: 1; }
.xpc--tier-pro500:hover .xpc__cta-pulse { animation: xpc-ring-out .9s cubic-bezier(0, .5, .5, 1) infinite; }
.xpc--tier-pro500:hover .xpc__cta-arrow { animation: xpc-arrow-turbo .42s ease-in-out infinite; }

@keyframes xpc-galaxy-spin { from { transform: translate(-50%, -50%) rotate(0deg); } to { transform: translate(-50%, -50%) rotate(360deg); } }
@keyframes xpc-grad-flow { 0% { background-position: 0% 50%; } 100% { background-position: 200% 50%; } }
@keyframes xpc-shimmer { 0% { left: -60%; } 100% { left: 135%; } }
@keyframes xpc-arrow-nudge { 0%, 100% { transform: translateX(0); } 50% { transform: translateX(5px); } }
@keyframes xpc-arrow-rush { 0%, 100% { transform: translateX(0); } 45% { transform: translateX(8px); } }
@keyframes xpc-arrow-turbo { 0%, 100% { transform: translateX(0); } 50% { transform: translateX(10px) scale(1.15); } }
@keyframes xpc-btn-breathe { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.028); } }
@keyframes xpc-btn-eager {
  0%, 100% { transform: scale(1) translateY(0); }
  35% { transform: scale(1.032) translateY(-1.5px); }
  65% { transform: scale(1.015) translateY(0.5px); }
}
@keyframes xpc-btn-restless {
  0%, 100% { transform: scale(1.02) translate(0, 0); }
  20% { transform: scale(1.038) translate(-1px, -1px); }
  40% { transform: scale(1.025) translate(1.2px, 0.5px); }
  60% { transform: scale(1.04) translate(-0.8px, 0.8px); }
  80% { transform: scale(1.028) translate(1px, -0.8px); }
}
@keyframes xpc-ring-out {
  0% { transform: scale(1); opacity: 0.65; }
  100% { transform: scale(1.07, 1.38); opacity: 0; }
}

/* Crackling electric lightning canvas around CTA button */
.xpc__cta-electric {
  position: absolute;
  inset: -12px;
  width: calc(100% + 24px);
  height: calc(100% + 24px);
  pointer-events: none;
  z-index: 4;
  opacity: 0;
  transition: opacity 180ms ease;
}
.xpc--tier-plus:hover .xpc__cta-electric,
.xpc--tier-pro100:hover .xpc__cta-electric,
.xpc--tier-pro200:hover .xpc__cta-electric,
.xpc--tier-pro500:hover .xpc__cta-electric {
  opacity: 1;
}
</style>
