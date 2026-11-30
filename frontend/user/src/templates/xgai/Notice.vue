<template>
  <div class="x-container xmisc">
    <header class="xmisc__head" style="max-width:880px;margin-inline:auto">
      <h1>{{ t('nav.notice') }}</h1>
      <p>{{ t('notice.subtitle') }}</p>
    </header>

    <!-- Site / Reseller Announcement -->
    <article
      v-if="siteAnnouncementHtml"
      class="xmisc__notice-card"
      style="max-width:880px;margin:0 auto 24px;padding:24px;border:1px solid var(--x-line);border-radius:var(--x-r-xl);background:var(--x-surface);"
    >
      <div class="xmisc__notice-meta" style="margin-bottom:10px;">
        <span class="xmisc__notice-tag">{{ t('nav.notice') }}</span>
      </div>
      <h2 v-if="siteAnnouncementTitle" style="font-size:18px;font-weight:700;margin:0 0 12px;">{{ siteAnnouncementTitle }}</h2>
      <div class="xmisc__notice-html" style="font-size:14px;line-height:1.8;overflow-wrap:anywhere;" v-html="siteAnnouncementHtml" />
    </article>

    <!-- Loading -->
    <div v-if="loading && !siteAnnouncementHtml" class="xmisc__notices">
      <div v-for="i in 6" :key="i" class="xmisc__sk"></div>
    </div>

    <!-- Notices -->
    <template v-else-if="notices.length > 0">
      <div class="xmisc__notices">
        <button
          v-for="notice in notices"
          :key="notice.id"
          type="button"
          class="xmisc__notice"
          @click="goToNotice(notice.slug)"
        >
          <div class="xmisc__notice-thumb">
            <img v-if="notice.thumbnail" :src="getImageUrl(notice.thumbnail)" :alt="getLocalizedText(notice.title)" loading="lazy" />
            <Bell v-else aria-hidden="true" />
          </div>
          <div class="xmisc__notice-body">
            <div class="xmisc__notice-meta">
              <span class="xmisc__notice-tag">{{ t('nav.notice') }}</span>
              <span class="xmisc__notice-date">{{ formatDate(notice.published_at) }}</span>
            </div>
            <p class="xmisc__notice-title">{{ getLocalizedText(notice.title) }}</p>
            <p class="xmisc__notice-summary">{{ getLocalizedText(notice.summary) }}</p>
          </div>
          <ChevronRight class="xmisc__notice-arrow" aria-hidden="true" />
        </button>
      </div>

      <div v-if="totalPages > 1" class="xmisc__pager">
        <button type="button" class="x-btn x-btn--ghost" :disabled="currentPage <= 1" @click="changePage(currentPage - 1)">
          <ChevronLeft aria-hidden="true" />
        </button>
        <span>{{ currentPage }} / {{ totalPages }}</span>
        <button type="button" class="x-btn x-btn--ghost" :disabled="currentPage >= totalPages" @click="changePage(currentPage + 1)">
          <ChevronRight aria-hidden="true" />
        </button>
      </div>
    </template>

    <!-- Empty -->
    <div v-else-if="!siteAnnouncementHtml" class="xmisc__empty" style="border:1px dashed var(--x-line-strong);border-radius:var(--x-r-xl);max-width:880px;margin-inline:auto">
      <Bell aria-hidden="true" />
      <p>{{ t('notice.empty') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DOMPurify from 'dompurify'
import { Bell, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { useAppStore } from '../../stores/app'
import { getImageUrl } from '../../utils/image'
import { processHtmlForDisplay } from '../../utils/content'
import { usePostList } from '../../composables/usePostList'
import './styles/xgai-misc.css'

const { t } = useI18n()
const appStore = useAppStore()

const {
  loading, posts: notices, currentPage, totalPages,
  getLocalizedText, formatDate, goToPost: goToNotice, changePage,
} = usePostList('notice', { title: () => t('nav.notice'), canonicalPath: '/notice' })

const siteAnnouncementTitle = computed(() => {
  const ann = appStore.config?.announcement
  if (!ann || ann.enabled === false) return ''
  return getLocalizedText(ann.title)
})

const siteAnnouncementHtml = computed(() => {
  const ann = appStore.config?.announcement
  if (!ann || ann.enabled === false) return ''
  const raw = String(getLocalizedText(ann.content) || '').trim()
  if (!raw) return ''
  return DOMPurify.sanitize(processHtmlForDisplay(raw), {
    ALLOWED_TAGS: ['p', 'br', 'strong', 'em', 'u', 's', 'code', 'pre', 'blockquote', 'ul', 'ol', 'li', 'a', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'span', 'div', 'img', 'hr', 'table', 'thead', 'tbody', 'tr', 'td', 'th', 'colgroup', 'col'],
    ALLOWED_ATTR: ['href', 'target', 'rel', 'src', 'alt', 'title', 'style', 'colspan', 'rowspan', 'width'],
    ALLOW_DATA_ATTR: false,
    ALLOWED_URI_REGEXP: /^(?:https?:|mailto:|tel:|#|\/(?!\/))/i,
  })
})
</script>
