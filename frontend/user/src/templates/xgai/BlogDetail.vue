<template>
  <div class="x-container xpost xpost--narrow">
    <div v-if="loading" class="xpost__detail-sk">
      <div class="xpost__sk" style="height:24px;width:40%" />
      <div class="xpost__sk" style="height:44px;width:75%" />
      <div class="xpost__sk" style="height:320px" />
    </div>

    <article v-else-if="post">
      <nav class="xpd__crumb">
        <RouterLink to="/">{{ t('nav.home') }}</RouterLink>
        <span>/</span>
        <RouterLink :to="backLink">{{ backText }}</RouterLink>
        <span>/</span>
        <b>{{ getLocalizedText(post.title) }}</b>
      </nav>

      <div class="xck__card xpost__article">
        <div v-if="post.thumbnail" class="xpost__cover">
          <img :src="getImageUrl(post.thumbnail)" :alt="getLocalizedText(post.title)" loading="lazy" />
        </div>

        <header class="xpost__article-head">
          <small>{{ post.type === 'blog' ? t('nav.blog') : t('nav.notice') }} · {{ formatDate(post.published_at) }}</small>
          <h1>{{ getLocalizedText(post.title) }}</h1>
          <p v-if="post.summary">{{ getLocalizedText(post.summary) }}</p>
        </header>

        <div class="prose max-w-none prose-a:text-primary prose-img:rounded-md" v-html="processHtmlForDisplay(getLocalizedText(post.content))" />

        <section v-if="displayProducts.length" class="xpost__related">
          <h2>{{ t('blog.relatedProducts') }}</h2>
          <div>
            <RouterLink v-for="rp in displayProducts" :key="rp.id" :to="`/products/${rp.slug}`">
              <img v-if="rp.image" :src="getImageUrl(rp.image)" :alt="getLocalizedText(rp.title)" loading="lazy" />
              <span>
                <b>{{ getLocalizedText(rp.title) }}</b>
                <small>{{ formatPrice(rp.price_amount) }}</small>
              </span>
            </RouterLink>
          </div>
        </section>

        <section v-if="relatedPosts.length" class="xpost__related">
          <h2>相关教程推荐</h2>
          <div>
            <RouterLink v-for="item in relatedPosts" :key="item.slug" :to="`/blog/${item.slug}`">
              <span>
                <b>{{ getLocalizedText(item.title) }}</b>
                <small>{{ formatDate(item.published_at) }}</small>
              </span>
            </RouterLink>
          </div>
        </section>

        <footer class="xpost__foot">
          <RouterLink :to="backLink" class="x-btn x-btn--ghost"><ArrowLeft /> {{ backText }}</RouterLink>
        </footer>
      </div>
    </article>

    <div v-else class="xpost__empty">
      <AlertCircle />
      <p>{{ t('blogDetail.notFound') }}</p>
      <RouterLink to="/blog" class="x-btn x-btn--primary">{{ t('blogDetail.backToBlog') }}</RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { AlertCircle, ArrowLeft } from 'lucide-vue-next'
import { api } from '../../api'
import { getImageUrl } from '../../utils/image'
import { processHtmlForDisplay } from '../../utils/content'
import { useBlogDetail } from '../../composables/useBlogDetail'
import './styles/xgai-post.css'

const { t } = useI18n()

const {
  loading, post, relatedProducts, getLocalizedText, formatDate, formatPrice, backLink, backText,
} = useBlogDetail()

const fallbackProducts = ref<any[]>([])
const relatedPosts = ref<any[]>([])
const displayProducts = computed(() => (relatedProducts.value.length ? relatedProducts.value : fallbackProducts.value))

const loadRecommendations = async () => {
  try {
    if (!relatedProducts.value.length) {
      const pRes = await api.get('/public/products', { params: { page: 1, page_size: 3 } })
      const items = pRes?.data?.data || []
      fallbackProducts.value = Array.isArray(items)
        ? items.slice(0, 3).map((p: any) => ({ ...p, image: p.image || (Array.isArray(p.images) ? p.images[0] : '') }))
        : []
    }
    const bRes = await api.get('/public/posts', { params: { type: 'blog', page: 1, page_size: 5 } })
    const posts = bRes?.data?.data || []
    const curSlug = post.value?.slug || ''
    relatedPosts.value = Array.isArray(posts) ? posts.filter((x: any) => x.slug !== curSlug).slice(0, 3) : []
  } catch {}
}

onMounted(loadRecommendations)
watch(() => post.value?.slug, loadRecommendations)
</script>
