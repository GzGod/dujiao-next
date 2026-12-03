/**
 * 按商品标题 / 分类识别 AI 品牌，用于商品图标和首页排序。
 * 只看前端拿到的公开字段，不依赖后端新增字段。
 */

export type AiBrand = 'openai' | 'grok' | 'other'

/** 品牌在商品中心的展示顺序：GPT 系列最前 */
const GROUP_ORDER = ['openai', 'claude', 'gemini', 'mac', 'kyc', 'ip', 'grok', 'other'] as const
type ProductGroup = typeof GROUP_ORDER[number]

export function storefrontGroup(product: any): ProductGroup {
  const slug = String(product?.category?.slug || '').trim().toLowerCase()
  if (slug === 'mac-rental' || slug === 'mac') return 'mac'
  if (slug === 'claude-accounts' || slug === 'claude') return 'claude'
  if (slug === 'openai' || slug === 'chatgpt') return 'openai'
  if (slug === 'gemini' || slug === 'ip') return slug
  if (/kyc|portal/.test(slug) || isKycServiceProduct(product)) return 'kyc'
  const identity = [textOf(product?.title), textOf(product?.slug)].join(' ')
  if (/claude/i.test(identity)) return 'claude'
  if (/gemini/i.test(identity)) return 'gemini'
  if (product?.slug === 'us-residential-ip-monthly') return 'ip'
  return detectAiBrand(product)
}

const textOf = (value: unknown): string => {
  if (typeof value === 'string') return value
  if (value && typeof value === 'object') return Object.values(value as Record<string, unknown>).filter((v) => typeof v === 'string').join(' ')
  return ''
}

export const detectAiBrand = (product: any): AiBrand => {
  const haystack = [
    textOf(product?.title),
    textOf(product?.category?.name),
    textOf(product?.category?.slug),
    textOf(product?.slug),
  ].join(' ')
  if (/chatgpt|\bgpt|openai|codex/i.test(haystack)) return 'openai'
  if (/grok|\bxai\b/i.test(haystack)) return 'grok'
  return 'other'
}

/** 品牌 logo（public/images/brands 下的静态文件），未知品牌返回空串 */
export const brandLogoUrl = (brand: AiBrand): string =>
  brand === 'other' ? '' : `/images/brands/${brand}.svg`

const priceOf = (product: any): number => {
  const value = Number(product?.promotion_price_amount || product?.price_amount || 0)
  return Number.isFinite(value) ? value : 0
}

/** 同品牌放一起，GPT 在前；同品牌内按价格从低到高 */
export const sortByBrandThenPrice = <T>(products: T[]): T[] =>
  products
    .map((product, index) => ({ product, index, brand: GROUP_ORDER.indexOf(storefrontGroup(product)) }))
    .sort((a, b) => a.brand - b.brand || priceOf(a.product) - priceOf(b.product) || a.index - b.index)
    .map((entry) => entry.product)

/** Product-specific artwork supplied by the storefront owner. */
export const productArtworkUrl = (product: any): string => {
  const text = [textOf(product?.title), textOf(product?.slug)].join(' ')
  if (product?.slug === 'us-residential-ip-monthly') return '/images/products/us-residential-ip-monthly.png'
  if (!/claude/i.test(text)) return ''
  let name = ''
  if (/门户|門戶|portal/i.test(text)) name = 'claude-korea-portal'
  else if (/非洲|africa/i.test(text) && /pro/i.test(text)) name = 'claude-africa-pro'
  else if (/kyc|韩国|韓國|korea/i.test(text)) name = 'claude-korea-kyc'
  else if (/max/i.test(text)) name = 'claude-us-max'
  else if (/pro/i.test(text)) name = 'claude-us-pro'
  return name ? `/images/products/${name}.png` : ''
}

/** Classification uses stable product/category metadata across all storefront languages. */
export const isKycServiceProduct = (product: any): boolean => {
  const category = [textOf(product?.category?.name), textOf(product?.category?.slug)].join(' ')
  const identity = [textOf(product?.slug), textOf(product?.title)].join(' ')
  // Account titles can contain "KYC-Verified"; those remain account products.
  if (/成品|帳號|账号|\baccount\b|ready-made/i.test(identity)) return false
  return /kyc|门户|門戶|portal|验证|驗證/i.test([category, identity].join(' '))
}
