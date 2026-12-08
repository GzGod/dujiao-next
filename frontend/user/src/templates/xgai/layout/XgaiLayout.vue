<template>
  <div class="xgai-scope">
    <XgaiHeader />

    <main class="xgai-main">
      <slot />
    </main>

    <footer class="xf">
      <div class="x-container xf__main">
        <div class="xf__brand">
          <RouterLink to="/" class="xh__logo">
            <img v-if="brandLogo" :src="brandLogo" :alt="brandName" class="xh__logo-img" />
            <template v-else>
              <span class="xh__mark" aria-hidden="true"><i /><i /><i /></span>
              <span>{{ brandName }}</span>
            </template>
          </RouterLink>
          <p>{{ brandDescription || t('xgai.footer.tagline') }}</p>
        </div>
        <div class="xf__col">
          <b>{{ t('xgai.footer.shop') }}</b>
          <RouterLink to="/products">{{ t('xgai.footer.allProducts') }}</RouterLink>
          <RouterLink :to="{ path: '/', hash: '#checker' }">{{ t('xgai.footer.checker') }}</RouterLink>
          <a :href="appStore.redemptionUrl()" target="_blank" rel="noopener noreferrer">{{ t('xgai.nav.redeem') }}</a>
          <RouterLink :to="ordersPath">{{ t('xgai.nav.orders') }}</RouterLink>
        </div>
        <div class="xf__col">
          <b>{{ t('xgai.footer.help') }}</b>
          <RouterLink :to="{ path: '/', hash: '#process' }">{{ t('xgai.footer.process') }}</RouterLink>
          <RouterLink v-if="noticeEnabled" to="/notice">{{ t('nav.notice') }}</RouterLink>
          <RouterLink v-if="aboutEnabled" to="/about">{{ t('nav.about') }}</RouterLink>
          <a v-if="contact?.telegram" :href="contact.telegram" target="_blank" rel="noopener noreferrer">Telegram</a>
          <a v-if="contact?.email" :href="`mailto:${contact.email}`">{{ t('footer.email') }}</a>
          <a v-if="contact?.support_url" :href="contact.support_url" target="_blank" rel="noopener noreferrer">{{ t('footer.supportUrl') }}</a>
        </div>
        <div class="xf__col">
          <b>{{ t('xgai.footer.partner') }}</b>
          <RouterLink to="/partner/apply">{{ t('xgai.partnerEntry.apply') }}</RouterLink>
          <RouterLink to="/api-docs">{{ t('xgai.footer.apiDocs') }}</RouterLink>
        </div>
      </div>
      <div class="x-container xf__bottom">
        <span v-if="!appStore.isResellerTenant">© {{ year }} {{ brandName }}</span>
        <span v-else />
        <span class="xf__legal">
          <RouterLink to="/terms">{{ t('footer.terms') }}</RouterLink>
          <RouterLink to="/privacy">{{ t('footer.privacy') }}</RouterLink>
          <a v-for="link in footerLinks" :key="link.name" :href="link.url || undefined" target="_blank" rel="noopener noreferrer">{{ link.name }}</a>
        </span>
      </div>
      <div class="x-container" style="padding:0 0 24px;font-size:12px;line-height:1.6;opacity:.55">
        Independent third-party recharge and account service. Not affiliated with, endorsed by, or sponsored by OpenAI, Anthropic, or Google. All product names and trademarks belong to their respective owners.
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../../../stores/app'
import XgaiHeader from './XgaiHeader.vue'
import { useTheme } from '../../../utils/theme'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig } from '../../../composables/useNavConfig'
import { getImageUrl } from '../../../utils/image'
import { getLocalizedText } from '../../../utils/resellerSiteConfig'
import '../styles/xgai.css'
import '../styles/xgai-layout.css'
// 卡片 / 输入框 / 提示条（.xck__*）各页共用，随外壳一起加载，避免直达非结算页时缺样式
import '../styles/xgai-checkout.css'

const { t } = useI18n()
const { theme } = useTheme()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()
const { noticeEnabled, aboutEnabled } = useNavConfig()

const year = new Date().getFullYear()

const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || '雪糕 AI')
// 分站独立 Logo 优先；未设置时沿用雪糕 AI 的日间 / 夜间品牌图。
const DEFAULT_BRAND_LOGO = '/brand/xuegaoai-horizontal-04f33b87fb.svg'
const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  if (raw) return getImageUrl(raw)
  return theme.value === 'dark' ? '/brand/xuegaoai-horizontal-dark-0333e3dc29.svg' : DEFAULT_BRAND_LOGO
})
const brandDescription = computed(() => getLocalizedText(appStore.config?.brand?.site_description as Record<string, string>, appStore.locale))
const contact = computed(() => appStore.config?.contact as { telegram?: string; email?: string; support_url?: string } | undefined)
const footerLinks = computed(() => {
  const links = appStore.config?.footer_links
  if (!Array.isArray(links)) return []
  return links
    .map((item: { name?: unknown; url?: unknown }) => ({
      name: typeof item?.name === 'string' ? item.name.trim() : getLocalizedText(item?.name as Record<string, string>, appStore.locale),
      url: String(item?.url || '').trim(),
    }))
    .filter((item) => item.name)
})

const ordersPath = computed(() => (userAuthStore.isAuthenticated ? '/me/orders' : '/guest/orders'))

onMounted(() => {
  // Toast / 弹窗等 Teleport 到 body 的浮层靠这个 class 拿到 xgai 令牌
  document.body.classList.add('xgai-tokens')
})
onUnmounted(() => {
  document.body.classList.remove('xgai-tokens')
})
</script>
