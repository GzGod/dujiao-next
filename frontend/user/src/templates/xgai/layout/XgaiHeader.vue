<template>
  <header class="xh">
    <div class="x-container xh__inner">
      <RouterLink to="/" class="xh__logo" :aria-label="brandName">
        <img v-if="brandLogo" :src="brandLogo" :alt="brandName" class="xh__logo-img" />
        <template v-else>
          <span class="xh__mark" aria-hidden="true"><i /><i /><i /></span>
          <span>{{ brandName }}</span>
        </template>
      </RouterLink>

      <nav class="xh__nav" :class="{ 'is-open': menuOpen }" :aria-label="t('xgai.nav.label')">
        <template v-for="(item, idx) in navItems" :key="item.key">
          <RouterLink :to="item.to" :class="{ 'is-current': item.match(route.path) }" @click="menuOpen = false">{{ item.label }}</RouterLink>
          <RouterLink v-if="idx === 0 && !appStore.isResellerTenant" to="/mac-rental" :class="{ 'is-current': route.path === '/mac-rental' }" @click="menuOpen = false">Mac 租赁</RouterLink>
        </template>
        <a :href="appStore.redemptionUrl()" target="_blank" rel="noopener noreferrer" @click="menuOpen = false">{{ t('xgai.nav.redeem') }}</a>
        <template v-for="item in customNav" :key="item.key">
          <RouterLink v-if="item.type === 'route'" :to="item.path" @click="menuOpen = false">{{ item.label }}</RouterLink>
          <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" @click="menuOpen = false">{{ item.label }}</a>
        </template>
        <div class="xh__nav-mobile">
          <RouterLink :to="accountPath" @click="menuOpen = false">{{ accountLabel }}</RouterLink>
          <button v-if="userAuthStore.isAuthenticated" type="button" @click="logout">{{ t('navbar.logout') }}</button>
          <div class="xh__langs">
            <button v-for="lang in languages" :key="lang.code" type="button" :class="{ 'is-active': appStore.locale === lang.code }" @click="changeLanguage(lang.code)">{{ lang.name }}</button>
          </div>
        </div>
      </nav>

      <div class="xh__actions">
        <ThemeSwitch />
        <div ref="langEl" class="xh__lang">
          <button type="button" class="xh__icon" :aria-label="t('navbar.selectLanguage')" @click="langOpen = !langOpen">
            <Languages />
          </button>
          <div v-if="langOpen" class="xh__menu">
            <button v-for="lang in languages" :key="lang.code" type="button" :class="{ 'is-active': appStore.locale === lang.code }" @click="changeLanguage(lang.code)">{{ lang.name }}</button>
          </div>
        </div>
        <RouterLink to="/cart" class="xh__icon xh__cart" :aria-label="t('navbar.cart')">
          <ShoppingBag />
          <span v-if="cartCount > 0">{{ cartCount }}</span>
        </RouterLink>
        <RouterLink :to="ordersPath" class="xh__text">{{ t('xgai.nav.orders') }}</RouterLink>
        <RouterLink :to="accountPath" class="xh__text">{{ accountLabel }}</RouterLink>
        <RouterLink v-if="showDesktopBuy" to="/products" class="x-btn x-btn--primary xh__buy">
          {{ t('xgai.nav.buy') }} <ArrowRight />
        </RouterLink>
        <button type="button" class="xh__burger" :class="{ 'is-open': menuOpen }" :aria-expanded="menuOpen" :aria-label="t('navbar.more')" @click="menuOpen = !menuOpen">
          <i /><i />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useMediaQuery } from '@vueuse/core'
import { ArrowRight, Languages, ShoppingBag } from 'lucide-vue-next'
import { useAppStore } from '../../../stores/app'
import ThemeSwitch from '../../../components/ThemeSwitch.vue'
import { useTheme } from '../../../utils/theme'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig } from '../../../composables/useNavConfig'
import { getImageUrl } from '../../../utils/image'
import '../styles/xgai.css'
import '../styles/xgai-layout.css'

const { t } = useI18n()
const { theme } = useTheme()
const route = useRoute()
const showDesktopBuy = useMediaQuery('(min-width: 861px)')
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { customNavItems } = useNavConfig()

const menuOpen = ref(false)
const langOpen = ref(false)
const langEl = ref<HTMLElement | null>(null)

const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || '雪糕 AI')
const DEFAULT_BRAND_LOGO = '/brand/xuegaoai-horizontal-04f33b87fb.svg'
const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  if (raw) return getImageUrl(raw)
  return theme.value === 'dark' ? '/brand/xuegaoai-horizontal-dark-0333e3dc29.svg' : DEFAULT_BRAND_LOGO
})

const cartCount = computed(() => cartStore.totalItems)
const ordersPath = computed(() => (userAuthStore.isAuthenticated ? '/me/orders' : '/guest/orders'))
const accountPath = computed(() => (userAuthStore.isAuthenticated ? '/me' : '/auth/login'))
const accountLabel = computed(() => (userAuthStore.isAuthenticated ? t('navbar.personalCenter') : t('navbar.login')))

const navItems = computed(() => [
  { key: 'products', to: '/products', label: t('xgai.nav.products'), match: (p: string) => p.startsWith('/products') || p.startsWith('/categories') },
  { key: 'checker', to: { path: '/', hash: '#checker' }, label: t('xgai.nav.checker'), match: () => false },
  { key: 'process', to: { path: '/', hash: '#process' }, label: t('xgai.nav.process'), match: () => false },
  { key: 'partner', to: '/partner/apply', label: t('xgai.nav.partner'), match: (p: string) => p === '/partner/apply' },
])
const customNav = computed(() => customNavItems.value)

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]
const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}
const logout = () => {
  userAuthStore.logout()
  menuOpen.value = false
}

watch(() => route.fullPath, () => { menuOpen.value = false })

const onDocClick = (e: MouseEvent) => {
  if (langOpen.value && langEl.value && !langEl.value.contains(e.target as Node)) langOpen.value = false
}
onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.body.classList.add('xgai-tokens')
})
onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
})
</script>
