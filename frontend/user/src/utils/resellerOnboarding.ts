import { resellerAPI, type ResellerManagementSnapshotData } from '../api'
import { countListedSkus } from './resellerProductSettings'
import { isStorefrontReady } from './resellerWorkspace'

async function hasListedProduct() {
  for (let page = 1; ; page++) {
    const response = await resellerAPI.productSettings({ configured: 'configured', page, page_size: 50 })
    const rows = response.data.data
    if (!Array.isArray(rows)) throw new Error('Invalid catalog response')
    if (rows.some(row => row.product_setting?.is_listed !== false && countListedSkus(row) > 0)) return true
    if (page >= Number(response.data.pagination?.total_page || response.data.pagination?.total_pages || 1)) return false
  }
}

export async function getOnboardingProgress(snapshot: ResellerManagementSnapshotData) {
  const [appearance, products] = await Promise.all([
    resellerAPI.siteConfig(),
    hasListedProduct(),
  ])
  const domain = snapshot.profile?.apply_domain
    ? snapshot.domains.find(item => item.domain === snapshot.profile?.apply_domain)
    : snapshot.domains.find(item => item.is_primary)
  return {
    appearance: Boolean(appearance.data.data?.config?.id),
    products: products,
    domainReady: Boolean(domain && isStorefrontReady(domain)),
  }
}
