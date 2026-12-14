import test, { type TestContext } from 'node:test'
import assert from 'node:assert/strict'
import { cancelPaymentChallenge, needsPaymentChallenge, paymentChallengeHeaders, paymentPrompt } from '../src/api/paymentChallenge.ts'

const request = () => paymentChallengeHeaders('/api/v1', key => key)
const tick = () => new Promise<void>(resolve => setImmediate(resolve))
const image = { enabled: true, image_required: true, image_id: 'a', image_base64: 'data:image/png;base64,AAA=' }
function mockChallenge(t: TestContext, ...challenges: object[]) {
  t.after(cancelPaymentChallenge)
  return t.mock.method(globalThis, 'fetch', async (url: string, opts: RequestInit) => {
    assert.equal(url, '/api/v1/public/payment-challenge')
    assert.equal(opts.cache, 'no-store')
    return Response.json({ status_code: 0, data: challenges.shift() })
  })
}

test('protect all customer order/payment creation routes, excluding previews, status and capture', () => {
  for (const path of ['/orders', '/guest/orders', '/payments', '/guest/payments', '/guest/orders/create-and-pay',
    '/orders/create-and-pay', '/wallet/recharge', '/public/gpt-upgrade/pay']) {
    assert.ok(needsPaymentChallenge('POST', path + '?a=b'))
    assert.ok(!needsPaymentChallenge('GET', path))
  }
  for (const path of ['/guest/payments/1/capture', '/guest/orders/preview', '/payments/qr-event', '/payments/gm-cashier',
    '/public/gpt-upgrade/check', '/orders/preview', '/payments/1/settle']) {
    assert.ok(!needsPaymentChallenge('POST', path))
  }
})

test('disabled is explicit, broken challenges do not allow payment', async t => {
  mockChallenge(t, { enabled: false }, {}, { enabled: true }, { ...image, image_id: '' })
  assert.deepEqual(await request(), {})
  for (let i = 0; i < 3; i++) await assert.rejects(request(), /paymentChallenge.failed/)
})

test('combined proof requires both answers, duplicate calls fail, no token reused on retry', async t => {
  const fetch = mockChallenge(t, { ...image, site_key: 'site' }, { enabled: true, site_key: 'site' })
  const pending = request()
  await assert.rejects(request(), /paymentChallenge.busy/)
  await tick()
  const prompt = paymentPrompt.value!
  prompt.submit('', '123456')
  prompt.submit('cf', '12')
  assert.equal(paymentPrompt.value, prompt)
  prompt.submit('cf', '123456')
  assert.deepEqual(await pending, {
    'X-Payment-Turnstile': 'cf', 'X-Payment-Image-Id': 'a', 'X-Payment-Image-Answer': '123456',
  })
  const retry = request()
  await tick()
  paymentPrompt.value!.submit('fresh', '')
  assert.deepEqual(await retry, { 'X-Payment-Turnstile': 'fresh' })
  assert.equal(fetch.mock.callCount(), 2)
})

test('image-only refresh replaces the old proof, cancellation and widget errors release the lock', async t => {
  mockChallenge(t, image, { ...image, image_id: 'b' }, image, { enabled: true, site_key: 'site' })
  const pending = request()
  await tick()
  const old = paymentPrompt.value!
  old.refresh()
  await tick()
  old.submit('', '123456')
  paymentPrompt.value!.submit('', '012345')
  assert.deepEqual(await pending, { 'X-Payment-Image-Id': 'b', 'X-Payment-Image-Answer': '012345' })
  const cancelled = request()
  await tick()
  cancelPaymentChallenge()
  await assert.rejects(cancelled, /paymentChallenge.cancelled/)
  const failed = request()
  await tick()
  paymentPrompt.value!.fail()
  await assert.rejects(failed, /paymentChallenge.failed/)
  assert.equal(paymentPrompt.value, undefined)
})

test('timed out challenges never submit', async t => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  mockChallenge(t, image)
  const pending = request()
  await tick()
  t.mock.timers.tick(120000)
  await assert.rejects(pending, /common.api.timeout/)
  assert.equal(paymentPrompt.value, undefined)
})
