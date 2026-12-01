<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { captchaAPI, type CaptchaPayload } from '../../api'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  modelValue?: CaptchaPayload
  disabled?: boolean
}>(), {
  modelValue: () => ({}),
  disabled: false,
})

const emit = defineEmits<{
  (event: 'update:modelValue', value: CaptchaPayload): void
  (event: 'config-stale'): void
}>()

const loading = ref(false)
const imageBase64 = ref('')
const captchaID = ref(props.modelValue?.captcha_id || '')
const captchaCode = ref(props.modelValue?.captcha_code || '')

const syncModel = () => {
  emit('update:modelValue', {
    captcha_id: captchaID.value,
    captcha_code: captchaCode.value,
  })
}

const refresh = async (clearCode = true) => {
  loading.value = true
  try {
    const res = await captchaAPI.image()
    const data = res.data?.data as { captcha_id?: string; image_base64?: string } | undefined
    captchaID.value = String(data?.captcha_id || '')
    imageBase64.value = String(data?.image_base64 || '')
    if (clearCode) {
      captchaCode.value = ''
    }
    syncModel()
  } catch {
    captchaID.value = ''
    imageBase64.value = ''
    captchaCode.value = ''
    syncModel()
    emit('config-stale')
  } finally {
    loading.value = false
  }
}

const clear = () => {
  captchaCode.value = ''
  syncModel()
}

watch(captchaCode, () => {
  syncModel()
})

onMounted(() => {
  refresh()
})

defineExpose({
  refresh,
  clear,
})
</script>

<template>
  <div class="flex items-center gap-2.5">
    <input
      v-model="captchaCode"
      type="text"
      class="h-10 min-w-0 flex-1 rounded-xl border border-white/15 bg-black/30 px-3.5 text-sm text-foreground placeholder:text-muted-foreground/70 focus:border-blue-500/60 focus:outline-none"
      :placeholder="t('auth.common.captchaCodePlaceholder')"
      :disabled="disabled"
      autocomplete="off"
    />
    <button
      type="button"
      class="group relative flex h-10 w-[118px] shrink-0 items-center justify-center overflow-hidden rounded-xl border border-white/15 bg-white/95 transition hover:border-blue-400/70 disabled:opacity-60"
      :title="t('auth.common.captchaRefresh')"
      :disabled="disabled || loading"
      @click="refresh()"
    >
      <img
        v-if="imageBase64"
        :src="imageBase64"
        alt="captcha"
        class="h-full w-full object-cover"
      />
      <span
        v-else
        class="text-xs text-neutral-500"
      >{{ loading ? '...' : t('auth.common.captchaRefresh') }}</span>
      <span
        class="pointer-events-none absolute inset-0 flex items-center justify-center bg-black/50 text-[11px] font-medium text-white opacity-0 transition group-hover:opacity-100"
      >
        {{ loading ? t('auth.common.captchaRefreshing') : t('auth.common.captchaRefresh') }}
      </span>
    </button>
  </div>
</template>
