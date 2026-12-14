import test from 'node:test'
import assert from 'node:assert/strict'
import { canRequestReplacement, inlinePayableAmount, shouldRefreshInlineOrder, embeddedGmCashierUrl } from '../src/utils/inlinePayment.ts'
import { isKycServiceProduct } from '../src/utils/aiBrand.ts'

test('shows the actual online amount after wallet deductions and fees, in settlement currency', () => {
  const order = { total_amount: '100', currency: 'CNY' }
  assert.deepEqual(inlinePayableAmount({ online_pay_amount: '60' }, order), { amount: '60', currency: 'CNY' })
  assert.deepEqual(inlinePayableAmount({ payable_amount: '62', online_pay_amount: '60' }, order), { amount: '62', currency: 'CNY' })
  assert.deepEqual(inlinePayableAmount({ payable_amount: '7.50', currency: 'GBP' }, order), { amount: '7.50', currency: 'GBP' })
  assert.deepEqual(inlinePayableAmount({ payable_amount: '0' }, order), { amount: '0', currency: 'CNY' })
  assert.deepEqual(inlinePayableAmount({}, order), { amount: '100', currency: 'CNY' })
})
test('keeps watching delayed GPT delivery after payment, but stops at code delivery or a terminal status', () => {
  for (const status of ['paid', 'processing', 'fulfilling', 'partially_delivered']) {
    assert.equal(shouldRefreshInlineOrder({ status }, true, false, true), true)
    assert.equal(shouldRefreshInlineOrder({ status }, true, true, false), false)
  }
  for (const status of ['refunded', 'canceled', 'expired']) assert.equal(shouldRefreshInlineOrder({ status }, true, false, false), false)
  assert.equal(shouldRefreshInlineOrder({ status: 'pending_payment' }, true, false, false), true)
  assert.equal(shouldRefreshInlineOrder({ status: 'pending_payment' }, true, false, true), false)
  assert.equal(shouldRefreshInlineOrder({ status: 'paid' }, false, false, false), false)
})
test('KYC verified accounts remain Claude products in every language while verification services stay in KYC', () => {
  assert.equal(isKycServiceProduct({ slug: 'claude-pro-africa-kyc-account-no-ip', title: { 'en-US': 'Claude Pro Africa KYC-Verified Account', 'zh-CN': 'Claude Pro 非洲过K号' } }), false)
  for (const title of ['Claude Pro Africa KYC-Verified Account', 'Claude Pro 非洲过K号', 'Claude Pro 非洲已過 K 帳號']) assert.equal(isKycServiceProduct({ slug: 'claude-pro-africa-kyc-account-no-ip', title }), false)
  assert.equal(isKycServiceProduct({ slug: 'korea-claude-kyc', title: '韩国 Claude KYC' }), true)
  assert.equal(isKycServiceProduct({ slug: 'portal-verification', title: '韓國 Claude 門戶驗證' }), true)
  assert.equal(isKycServiceProduct({ title: 'GPT Plus' }), false)
})

test('embeds only the owned GM cashier and never arbitrary URLs or production fixtures', () => {
  assert.equal(embeddedGmCashierUrl('https://pay.xuegaogx.cc/pay/checkout-counter/trade123'), 'https://pay.xuegaogx.cc/pay/checkout-counter/trade123')
  assert.equal(embeddedGmCashierUrl('https://evil.test/cashier/trade123'), '')
  assert.equal(embeddedGmCashierUrl('https://pay.xuegaogx.cc.evil.test/cashier/id'), '')
  assert.equal(embeddedGmCashierUrl('http://127.0.0.1:4189/cashier/candidate-select'), '')
  assert.equal(embeddedGmCashierUrl('http://127.0.0.1:4189/cashier/candidate-select', true), 'http://127.0.0.1:4189/cashier/candidate-select')
})

test('parent order detects GPT items from children and keeps checking delivered snapshots missing a code', async () => {
  const { inlineOrderItems } = await import('../src/utils/inlinePayment.ts')
  assert.equal(inlineOrderItems({items: [], children: [{items: [{title:'GPT Pro 200'}]}]})[0].title, 'GPT Pro 200')
  assert.equal(shouldRefreshInlineOrder({status:'delivered'}, true, false, false), true)
  assert.equal(shouldRefreshInlineOrder({status:'delivered'}, true, true, false), false)
})

test('only the first two QR reports on a pending order allow manual replacement', () => {
  for (const count of [1, 2]) assert.ok(canRequestReplacement('pending_payment', count))
  for (const count of [0, 3, 4]) assert.ok(!canRequestReplacement('pending_payment', count))
  for (const status of [undefined, 'paid', 'processing', 'canceled', 'expired', 'refunded']) {
    assert.ok(!canRequestReplacement(status, 1))
  }
})
