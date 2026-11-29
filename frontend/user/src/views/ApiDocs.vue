<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiCredentialAPI, type PartnerGuide } from '../api/credential'
import PartnerGuideContent from './PartnerGuideContent.vue'

const { t } = useI18n()
const guide = shallowRef<PartnerGuide>()
const failed = shallowRef(false)
onMounted(async () => {
  try { guide.value = (await apiCredentialAPI.docs()).data.data }
  catch { failed.value = true }
})
</script>
<template>
  <PartnerGuideContent v-if="guide" :guide="guide" />
  <main v-else-if="failed" class="x-container py-20">
    <p>{{ t('xgai.partnerEntry.docsRestricted') }}</p>
    <RouterLink class="x-link" to="/me/api">{{ t('xgai.partnerEntry.apiApply') }}</RouterLink>
  </main>
</template>
