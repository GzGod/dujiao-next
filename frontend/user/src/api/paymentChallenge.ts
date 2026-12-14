import { shallowRef } from 'vue'

const protectedPaths = new Set([
  '/orders', '/guest/orders',
  '/orders/create-and-pay', '/guest/orders/create-and-pay',
  '/payments', '/guest/payments',
  '/wallet/recharge', '/public/gpt-upgrade/pay',
])

export function needsPaymentChallenge(method: string, path: string) {
  return method === 'POST' && protectedPaths.has(path.split('?')[0] || '')
}

interface Challenge {
  enabled: boolean
  site_key?: string
  image_required?: boolean
  image_id?: string
  image_base64?: string
}

export interface PaymentPrompt {
  challenge: Challenge
  submit: (token: string, answer: string) => void
  refresh: () => void
  fail: () => void
}

export const paymentPrompt = shallowRef<PaymentPrompt>()
let cancel: (() => void) | undefined
export function cancelPaymentChallenge() {
  cancel?.()
}

type Headers = Record<string, string>

// Each submission owns a fresh challenge. Never share proofs between orders or retry a POST.
export async function paymentChallengeHeaders(baseURL: string, t: (key: string) => string): Promise<Headers> {
  if (cancel) throw new Error(t('paymentChallenge.busy'))
  const controller = new AbortController()
  const fail = () => controller.abort(new Error(t('paymentChallenge.failed')))
  cancel = () => controller.abort(new Error(t('paymentChallenge.cancelled')))
  const timer = setTimeout(() => controller.abort(new Error(t('common.api.timeout'))), 120_000)
  const { signal } = controller
  try {
    while (true) {
      const requestTimeout = setTimeout(fail, 15_000)
      let challenge: Challenge
      try {
        const response = await fetch(baseURL + '/public/payment-challenge', { signal, cache: 'no-store' })
        if (!response.ok) throw new Error()
        const result = await response.json()
        if (result?.status_code !== 0 || typeof result.data?.enabled !== 'boolean') throw new Error()
        challenge = result.data
      } finally {
        clearTimeout(requestTimeout)
      }
      signal.throwIfAborted()
      if (!challenge.enabled) return {}
      if (!challenge.site_key && !challenge.image_required) throw new Error()
      if (challenge.image_required && (!challenge.image_id || !challenge.image_base64?.startsWith('data:image/'))) {
        throw new Error()
      }

      const headers = await new Promise<Headers | null>((resolve, reject) => {
        const aborted = () => reject(signal.reason)
        signal.addEventListener('abort', aborted, { once: true })
        const finish = (value: Headers | null) => {
          if (paymentPrompt.value?.challenge !== challenge) return
          signal.removeEventListener('abort', aborted)
          paymentPrompt.value = undefined
          resolve(value)
        }
        paymentPrompt.value = {
          challenge, fail,
          refresh: () => finish(null),
          submit(token, answer) {
            const proof: Headers = {}
            if (challenge.site_key) {
              if (!token) return
              proof['X-Payment-Turnstile'] = token
            }
            if (challenge.image_required && challenge.image_id) {
              if (!/^\d{6}$/.test(answer)) return
              proof['X-Payment-Image-Id'] = challenge.image_id
              proof['X-Payment-Image-Answer'] = answer
            }
            finish(proof)
          },
        }
      })
      signal.throwIfAborted()
      if (headers) return headers
    }
  } catch {
    throw signal.reason || new Error(t('paymentChallenge.failed'))
  } finally {
    clearTimeout(timer)
    cancel = undefined
    paymentPrompt.value = undefined
  }
}
