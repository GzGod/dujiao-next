<template>
  <div id="app" class="min-h-screen bg-background text-foreground flex flex-col">
    <!-- 首次访问还不知道站点用哪套模板时先不渲染外壳，等配置返回（见 shellReady） -->
    <template v-if="shellReady">
      <!-- vault 模板：自带顶栏/页脚的外壳包裹页面（控制台仍走下方分支） -->
      <VaultLayout v-if="isVault && !isResellerConsole">
        <ErrorBoundary>
          <RouterView v-slot="{ Component }">
            <Transition name="page-fade" mode="out-in">
              <component :is="Component" />
            </Transition>
          </RouterView>
        </ErrorBoundary>
      </VaultLayout>

      <!-- xgai 模板：雪糕 AI 外壳（控制台仍走下方分支） -->
      <XgaiLayout v-else-if="isXgai && !isResellerConsole">
        <ErrorBoundary>
          <RouterView v-slot="{ Component }">
            <Transition name="page-fade" mode="out-in">
              <component :is="Component" />
            </Transition>
          </RouterView>
        </ErrorBoundary>
      </XgaiLayout>

      <!-- classic 模板 / 分销控制台（保持原有结构不变） -->
      <template v-else>
        <Navbar v-if="!isResellerConsole" />
        <main class="flex-1" :class="isResellerConsole ? '' : 'pb-14 lg:pb-0'">
          <ErrorBoundary>
            <RouterView v-slot="{ Component }">
              <Transition name="page-fade" mode="out-in">
                <component :is="Component" />
              </Transition>
            </RouterView>
          </ErrorBoundary>
        </main>
        <Footer v-if="!isResellerConsole" />
        <BackToTop v-if="!isResellerConsole" />
        <MobileBottomNav v-if="!isResellerConsole" />
      </template>
    </template>

    <div v-if="initialNavigationReady && !shellReady && !appStore.loading" class="m-auto text-center" role="status">
      <p>{{ $t('emptyState.error') }}</p>
      <button type="button" class="mt-3 underline" @click="appStore.loadConfig()">{{ $t('emptyState.retry') }}</button>
    </div>
    <Loading :loading="appStore.loading" />
    <Toast />
    <FloatingSupport v-if="shellReady" />
    <ConfirmDialog />
    <PaymentChallengeDialog v-if="paymentPrompt" :prompt="paymentPrompt" />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useHead } from '@unhead/vue'
import { useAppStore } from './stores/app'
import { getActiveTemplate, rememberTemplate } from './templates/registry'
import Navbar from './components/Navbar.vue'
import Footer from './components/Footer.vue'
import Loading from './components/Loading.vue'
import Toast from './components/Toast.vue'
import FloatingSupport from './components/FloatingSupport.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import PaymentChallengeDialog from './components/captcha/PaymentChallengeDialog.vue'
import { paymentPrompt, cancelPaymentChallenge } from './api/paymentChallenge'
import ErrorBoundary from './components/ErrorBoundary.vue'
import BackToTop from './components/BackToTop.vue'
import MobileBottomNav from './components/MobileBottomNav.vue'

// vault 外壳按需加载，classic 用户不会拉取其 chunk/样式
const VaultLayout = defineAsyncComponent(() => import('./templates/vault/layout/VaultLayout.vue'))
const XgaiLayout = defineAsyncComponent(() => import('./templates/xgai/layout/XgaiLayout.vue'))

// config 由 router.beforeEach 统一加载，无需在此重复调用
const appStore = useAppStore()
useHead({style:()=>{
 const color=appStore.isResellerTenant ? appStore.config?.reseller_theme?.primary_color : ''
 if(typeof color!=='string'||!/^#[\da-f]{6}$/i.test(color))return []
 return [{key:'reseller-brand-color',innerHTML:`:root,:root.dark{--brand-600:${color};--brand-700:color-mix(in srgb,${color} 85%,black);--brand-50:color-mix(in srgb,${color} 8%,transparent);--primary:${color};--ui-accent:${color};--ui-accent-hover:color-mix(in srgb,${color} 85%,black)}html .xgai-scope,html body.xgai-tokens,html.dark .xgai-scope,html.dark body.xgai-tokens{--x-blue:${color};--x-blue-strong:color-mix(in srgb,${color} 85%,black);--x-blue-soft:color-mix(in srgb,${color} 8%,transparent);--x-blue-tint:color-mix(in srgb,${color} 10%,white);--x-dark-accent:${color};--ui-accent:${color};--ui-accent-hover:color-mix(in srgb,${color} 85%,black)}`}]
}})

const route = useRoute()
watch(() => route.fullPath, cancelPaymentChallenge)
useHead({ script: () => {
  const brand = appStore.config?.brand
  const base = String(brand?.site_url || '').replace(/\/$/, '')
  if (!base || !brand?.site_name || ['/me', '/auth', '/guest', '/orders', '/cart', '/checkout', '/pay'].some((p) => route.path === p || route.path.startsWith(p + '/'))) return []
  return [{ key: 'site-identity', type: 'application/ld+json', innerHTML: JSON.stringify({
    '@context': 'https://schema.org', '@graph': [
      { '@type': 'Organization', '@id': base + '/#organization', name: brand.site_name, url: base + '/' },
      { '@type': 'WebSite', '@id': base + '/#website', name: brand.site_name, url: base + '/', publisher: { '@id': base + '/#organization' } },
    ],
  }).replace(/</g, '\\u003c') }]
} })

useHead({ meta: () => {
  const privatePath = ['/me', '/auth', '/guest', '/orders', '/recharge-orders', '/cart', '/checkout', '/pay']
    .some((prefix) => route.path === prefix || route.path.startsWith(prefix + '/'))
  const sensitiveQuery = ['code', 'session', 'password', 'token', 'email'].some((key) => key in route.query)
  return privatePath || sensitiveQuery || route.name === 'not-found'
    ? [{ name: 'robots', content: 'noindex, nofollow, noarchive' }] : []
} })

const isResellerConsole = computed(() => route.meta.resellerConsole === true)
// getActiveTemplate 读取 appStore.config（响应式），config 加载后会重新计算
const isVault = computed(() => getActiveTemplate() === 'vault')
const isXgai = computed(() => getActiveTemplate() === 'xgai')

// Cached template names cannot identify the current tenant's brand.
const shellReady = computed(() => !!appStore.config)
const initialNavigationReady = ref(false)
void useRouter().isReady().then(() => { initialNavigationReady.value = true })
watch(() => appStore.config?.storefront_template, (value) => rememberTemplate(value), { immediate: true })
</script>

<style>
.page-fade-enter-active,
.page-fade-leave-active {
  transition: opacity 200ms ease;
}

.page-fade-enter-from,
.page-fade-leave-to {
  opacity: 0;
}
</style>
