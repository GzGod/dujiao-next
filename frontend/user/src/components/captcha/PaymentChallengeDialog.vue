<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { cancelPaymentChallenge, type PaymentPrompt } from '../../api/paymentChallenge'
import TurnstileCaptcha from './TurnstileCaptcha.vue'

const props = defineProps<{ prompt: PaymentPrompt }>()
const { t } = useI18n()
const dialog = ref<HTMLDialogElement>()
const token = ref('')
const answer = ref('')
const challenge = computed(() => props.prompt.challenge)
const ready = computed(() => (!challenge.value.site_key || !!token.value)
  && (!challenge.value.image_required || /^\d{6}$/.test(answer.value)))

function onToken(value: string) {
  token.value = value
  if (!challenge.value.image_required && value) props.prompt.submit(value, '')
}

onMounted(() => {
  if (!dialog.value?.showModal) return props.prompt.fail()
  dialog.value.showModal()
})
</script>

<template>
  <dialog ref="dialog" class="m-auto w-[calc(100%-1rem)] max-w-sm rounded-2xl border bg-card p-4 text-card-foreground shadow-xl backdrop:bg-black/50"
    aria-labelledby="payment-verification" @keydown.stop @cancel.prevent="cancelPaymentChallenge">
    <form class="space-y-4" @submit.prevent="prompt.submit(token, answer)">
      <h2 id="payment-verification" class="text-lg font-semibold">{{ t('paymentChallenge.title') }}</h2>
      <TurnstileCaptcha v-if="challenge.site_key" :site-key="challenge.site_key" action="payment"
        @update:model-value="onToken" @unavailable="prompt.fail" />
      <template v-if="challenge.image_required">
        <button type="button" class="flex w-full items-center justify-between gap-2 text-sm text-primary" @click="prompt.refresh">
          <img class="min-w-0 max-w-[70%] rounded-lg" :src="challenge.image_base64" :alt="t('auth.common.captchaLabel')" />
          {{ t('auth.common.captchaRefresh') }}
        </button>
        <input v-model="answer" autofocus inputmode="numeric" pattern="[0-9]{6}" maxlength="6" autocomplete="off"
          class="w-full rounded-xl border bg-background px-3 py-2 text-base"
          :aria-label="t('paymentChallenge.code')" :placeholder="t('paymentChallenge.code')" />
      </template>
      <div class="flex justify-end gap-3">
        <button type="button" class="rounded-xl border px-4 py-2" @click="cancelPaymentChallenge">{{ t('common.cancel') }}</button>
        <button v-if="challenge.image_required" type="submit" :disabled="!ready"
          class="rounded-xl bg-primary px-4 py-2 text-primary-foreground disabled:opacity-50">{{ t('paymentChallenge.continue') }}</button>
      </div>
    </form>
  </dialog>
</template>
