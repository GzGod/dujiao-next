<template>
  <div class="x-container mac-page">
    <!-- Hero -->
    <section class="mac-hero">
      <div class="mac-hero__badge">Apple Silicon · 独立物理机 · 含 Claude 高阶账号</div>
      <h1>雪糕AI Mac mini 云端物理机租赁</h1>
      <p>
        独享台湾原生环境 Apple Silicon 物理 Mac mini，预装开发环境并打包正版 Claude Max / Ultra 账号，
        7×24 小时稳定在线，支持屏幕共享与 SSH 远程直连，支付宝 / USDT 一键下单开通。
      </p>
      <div class="mac-hero__actions">
        <a href="#mac-plans" class="x-btn x-btn--primary">查看租赁方案 →</a>
        <RouterLink to="/products" class="x-btn x-btn--ghost">返回订阅商城</RouterLink>
      </div>
    </section>

    <!-- 核心优势 -->
    <section class="mac-features">
      <article class="xck__card mac-feat">
        <h3>100% 独立物理机</h3>
        <p>非虚拟化共享容器，独享完整 Apple Silicon 算力、独立内存与 SSD，编译构建与 AI Agent 长期运行不卡顿。</p>
      </article>
      <article class="xck__card mac-feat">
        <h3>打包 Claude Max / Ultra</h3>
        <p>每台套餐均包含对应周期的 Claude Max 或 Claude Ultra 正版账号，到手即可直接运行 Claude Code 与开发工具链。</p>
      </article>
      <article class="xck__card mac-feat">
        <h3>台湾原生稳定网络</h3>
        <p>机房直连低延迟，支持 RustDesk / macOS 屏幕共享 / SSH 远程接入，兼顾纯净环境与流畅操作体验。</p>
      </article>
    </section>

    <!-- 租赁方案（直接拉取主站商品，走主站支付） -->
    <section id="mac-plans" class="mac-plans">
      <div class="mac-plans__head">
        <h2>选择 Mac mini 租赁方案</h2>
        <p>所有方案均走雪糕AI 官方收银台，支持支付宝 / USDT / 余额支付，下单后客服快速交付远程连接信息。</p>
      </div>

      <div v-if="loading" class="mac-grid">
        <div v-for="n in 3" :key="n" class="xck__card mac-card mac-card--sk" />
      </div>

      <div v-else class="mac-grid">
        <article v-for="plan in plans" :key="plan.slug" class="xck__card mac-card">
          <div class="mac-card__top">
            <span class="mac-card__tag">{{ plan.tag }}</span>
            <h3>{{ plan.title }}</h3>
            <p class="mac-card__desc">{{ plan.desc }}</p>
          </div>
          <div class="mac-card__price">
            <b>¥{{ plan.price }}</b>
            <span>/ 月</span>
          </div>
          <RouterLink :to="`/products/${plan.slug}`" class="x-btn x-btn--primary mac-card__cta">
            立即租用 →
          </RouterLink>
        </article>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'

interface PlanItem {
  slug: string
  title: string
  price: string
  tag: string
  desc: string
}

const DEFAULT_PLANS: PlanItem[] = [
  {
    slug: 'tw-mac-mini-claude-max-monthly',
    title: '台湾 Mac mini 租赁 + Claude Max 账号一个月',
    price: '2388.00',
    tag: '热门入门',
    desc: '台湾独立 Mac mini 物理机 + Claude Max 账号月付，适合主力开发者与 Claude Code 日常使用。',
  },
  {
    slug: 'tw-mac-mini-m6-claude-max-monthly',
    title: '台湾 Mac mini 租赁（M4 升级至 M6）+ Claude Max 账号一个月',
    price: '2688.00',
    tag: '高配算力',
    desc: '升级款高算力 Mac mini 物理机 + Claude Max 账号月付，多项目并行编译更流畅。',
  },
  {
    slug: 'mac-mini-claude-ultra-monthly',
    title: 'Mac mini 租赁 + Claude Ultra 账号一个月',
    price: '3588.00',
    tag: '旗舰额度',
    desc: '独立 Mac mini 物理机 + Claude Ultra 旗舰账号月付，全天候高强度 Agent 开发首选。',
  },
  {
    slug: 'tw-mac-mini-claude-ultra-monthly',
    title: '台湾 Mac mini 租赁 + Claude Ultra 账号一个月',
    price: '3588.00',
    tag: '台湾旗舰',
    desc: '台湾独立 Mac mini 物理机 + Claude Ultra 旗舰账号月付，低延迟原生环境。',
  },
  {
    slug: 'tw-mac-mini-m6-claude-ultra-monthly',
    title: '台湾 Mac mini 租赁（M4 升级至 M6）+ Claude Ultra 账号一个月',
    price: '3888.00',
    tag: '顶配满血',
    desc: '顶配升级款台湾 Mac mini + Claude Ultra 旗舰账号月付，算力与配额双拉满。',
  },
]

const loading = ref(false)
const plans = ref<PlanItem[]>(DEFAULT_PLANS)

onMounted(async () => {
  loading.value = true
  try {
    const res = await api.get('/public/products', { params: { page: 1, page_size: 50 } })
    const items = Array.isArray(res?.data?.data) ? res.data.data : []
    const bySlug = new Map<string, any>(items.map((p: any) => [String(p.slug || ''), p]))
    plans.value = DEFAULT_PLANS.map((d) => {
      const live = bySlug.get(d.slug)
      if (!live) return d
      const title = typeof live.title === 'string' ? live.title : (live.title?.['zh-CN'] || d.title)
      return {
        ...d,
        title,
        price: String(live.price_amount || d.price),
      }
    })
  } catch {
    // keep default plans
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.mac-page {
  padding-block: 48px 80px;
  display: grid;
  gap: 48px;
}
.mac-hero {
  text-align: center;
  max-width: 760px;
  margin-inline: auto;
  display: grid;
  gap: 16px;
  justify-items: center;
}
.mac-hero__badge {
  display: inline-flex;
  align-items: center;
  padding: 6px 14px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  color: var(--x-blue);
  background: var(--x-blue-soft);
  border: 1px solid var(--x-line-strong);
}
.mac-hero h1 {
  margin: 0;
  font-size: clamp(28px, 4vw, 44px);
  font-weight: 750;
  letter-spacing: -0.02em;
  color: var(--x-ink);
}
.mac-hero p {
  margin: 0;
  font-size: 15px;
  line-height: 1.75;
  color: var(--x-ink-3);
}
.mac-hero__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 8px;
}
.mac-features {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}
.mac-feat {
  padding: 24px;
}
.mac-feat h3 {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 650;
  color: var(--x-ink);
}
.mac-feat p {
  margin: 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--x-ink-3);
}
.mac-plans__head {
  margin-bottom: 20px;
}
.mac-plans__head h2 {
  margin: 0 0 6px;
  font-size: 24px;
  font-weight: 700;
  color: var(--x-ink);
}
.mac-plans__head p {
  margin: 0;
  font-size: 14px;
  color: var(--x-ink-3);
}
.mac-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 18px;
}
.mac-card {
  padding: 24px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 18px;
}
.mac-card--sk {
  min-height: 220px;
  opacity: 0.45;
}
.mac-card__tag {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  background: var(--x-blue-soft);
  color: var(--x-blue);
  margin-bottom: 10px;
}
.mac-card h3 {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 650;
  line-height: 1.45;
  color: var(--x-ink);
}
.mac-card__desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.65;
  color: var(--x-ink-3);
}
.mac-card__price {
  display: flex;
  align-items: baseline;
  gap: 4px;
}
.mac-card__price b {
  font-size: 28px;
  font-weight: 750;
  color: var(--x-ink);
}
.mac-card__price span {
  font-size: 13px;
  color: var(--x-ink-3);
}
.mac-card__cta {
  width: 100%;
  justify-content: center;
}
@media (max-width: 820px) {
  .mac-features {
    grid-template-columns: 1fr;
  }
}
</style>
