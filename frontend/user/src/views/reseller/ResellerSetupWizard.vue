<template>
  <StoreBuilder v-if="loaded" v-model="state" v-model:lang="lang" v-model:note="notice"
    :domain="domain?.domain || snapshot.profile?.apply_domain || ''" :records="records" :busy="busy"
    @advance="advance" @verify="verify" @bind-domain="bindDomain" @upload="upload" @workspace="router.push('/reseller')" />
  <div v-else class="p-6" role="status">{{ notice || t('resellerConsole.common.loading') }}
    <button v-if="notice" @click="initialize">{{ t('orders.filters.refresh') }}</button>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import StoreBuilder from '../../components/reseller/StoreBuilder.vue'
import '../../templates/xgai/styles/xgai.css'
import { resellerAPI } from '../../api'
import type { ResellerManagementSnapshotData, ResellerProductSettingDetailData, ResellerProductSettingPayloadItem, ResellerProductSettingData } from '../../api/types'
import { useAppStore } from '../../stores/app'
import { getLocalizedText } from '../../utils/resellerSiteConfig'
import { getOnboardingProgress } from '../../utils/resellerOnboarding'
import { isStorefrontReady } from '../../utils/resellerWorkspace'

const props = defineProps<{snapshot:ResellerManagementSnapshotData}>()
const router = useRouter(), app = useAppStore()
const { t } = useI18n()
const lang = computed({get:()=>app.locale as 'zh-CN'|'zh-TW'|'en-US',set:value=>app.setLocale(value)})
const current = ref(props.snapshot)
const domain = computed(()=>current.value.profile?.apply_domain
  ? current.value.domains.find(row=>row.domain===current.value.profile?.apply_domain)
  : (current.value.domains.find(row=>row.is_primary) || current.value.domains[0]))
const records = computed(()=>{
  const dns=domain.value?.dns
  if(!dns)return []
  const address={type:dns.a?'A':'CNAME',host:dns.record_name || '@',value:dns.a || dns.cname}
  const proof=dns.txt_host?[{type:'TXT',host:dns.txt_host,value:dns.txt_value}]:[]
  if(dns.a && dns.txt_host?.startsWith('_acme-challenge.'))return dns.status==='pending_tls'?proof:[address]
  return [address,...proof].filter(row=>row.value)
})
interface ProductRow {
  key:string; title:string; listed:boolean; price:number; cost:string
  productId:number; skuId:number; originalPrice:number; originalListed:boolean; rule?:ResellerProductSettingData
}
const state=ref({step:0,name:'',color:'#0071e3',logo:'',favicon:'',verified:false,products:[] as ProductRow[]})
const busy=ref(false), loaded=ref(false), notice=ref('')
function failure(error:unknown){notice.value=error instanceof Error ? error.message : t('personalCenter.common.saveFailed')}
async function initialize(){
  busy.value=true; notice.value=''
  try {
    const [appearance,progress]=await Promise.all([resellerAPI.siteConfig(),getOnboardingProgress(current.value)])
    const config=appearance.data.data?.config
    const products:ProductRow[]=[]
    for(let page=1;;page++){
      const result=await resellerAPI.productSettings({page,page_size:50})
      const details:ResellerProductSettingDetailData[]=result.data.data
      for(const item of details){
        const skus=item.skus.filter(s=>s.is_active)
        for(const sku of (item.skus.length ? skus : [undefined])){
          const rule=sku?.setting || item.product_setting
          const cost=sku?.base_price_amount || item.product.price_amount
          const price=Number(sku?.effective_price_amount || rule?.effective_price_amount || cost)
          const listed=rule?.is_listed!==false
          const title=getLocalizedText(item.product.title,lang.value)+(skus.length>1?' · '+sku?.sku_code:'')
          products.push({key:item.product.id+'-'+(sku?.id || 0),title,price,listed,cost,productId:item.product.id,skuId:sku?.id || 0,originalPrice:price,originalListed:listed,rule})
        }
      }
      if(page>=(result.data.pagination?.total_page || 1))break
    }
    state.value={name:config?.site_name || '',color:config?.theme?.primary_color || '#0071e3',logo:config?.logo || '',favicon:config?.favicon || '',products,verified:progress.domainReady,step:!progress.appearance?0:!progress.products?1:!progress.domainReady?2:3}
    loaded.value=true
  }catch(error){failure(error)}finally{busy.value=false}
}
async function saveProducts(){
  const grouped=new Map<number,ResellerProductSettingPayloadItem[]>()
  for(const row of state.value.products){
    const changedPrice=row.price!==row.originalPrice
    if(row.rule?.id && !changedPrice && row.originalListed===row.listed)continue
    const rule=row.rule
    const settings=grouped.get(row.productId) || []
    settings.push({sku_id:row.skuId,is_listed:row.listed,pricing_mode:changedPrice?'fixed_price':rule?.pricing_mode || 'inherit',
      fixed_price_amount:changedPrice?row.price.toFixed(2):rule?.fixed_price_amount || '0',markup_percent:rule?.markup_percent || '0',
      fixed_markup_amount:rule?.fixed_markup_amount || '0',sort_order:rule?.sort_order || 0})
    grouped.set(row.productId,settings)
  }
  for(const [id,settings] of grouped) {
    await resellerAPI.updateProductSettings(id,{settings})
    for (const setting of settings) {
      const row = state.value.products.find(item=>item.productId===id && item.skuId===setting.sku_id)!
      row.rule={...row.rule,...setting,product_id:id}
      row.originalPrice=row.price
      row.originalListed=row.listed
    }
  }
}
async function advance(){
  if(busy.value)return
  busy.value=true;notice.value=''
  try{
    if(state.value.step===0){
      const config=(await resellerAPI.siteConfig()).data.data?.config
      await resellerAPI.updateSiteConfig({...config,site_name:state.value.name,logo:state.value.logo,favicon:state.value.favicon,
        theme:{...config?.theme,template:config?.theme?.template || 'inherit',primary_color:state.value.color}})
    }else if(state.value.step===1){await saveProducts()}
    else if(!state.value.verified)return
    state.value.step++
  }catch(error){failure(error)}finally{busy.value=false}
}
async function bindDomain(raw:string){
  if(busy.value)return
  const cleaned=raw.trim().toLowerCase()
  if(!cleaned)return
  busy.value=true;notice.value=''
  try{
    await resellerAPI.submitDomain({domain:cleaned})
    current.value=(await resellerAPI.managementProfile()).data.data
    state.value.verified=!!domain.value && isStorefrontReady(domain.value)
  }catch(error){failure(error)}finally{busy.value=false}
}
async function verify(){
  if(busy.value)return
  busy.value=true
  try{
    if(domain.value?.id) await resellerAPI.recheckDomain(domain.value.id)
    current.value=(await resellerAPI.managementProfile()).data.data
    state.value.verified=!!domain.value && isStorefrontReady(domain.value)
    notice.value=state.value.verified?'':t('storefrontSetup.wait')
  }catch(error){failure(error)}finally{busy.value=false}
}
// DNS provisioning is asynchronous. Poll the read-only snapshot while the
// visible wizard waits, without repeatedly enqueueing verification jobs.
watch(() => loaded.value && state.value.step === 2 && !state.value.verified && domain.value?.id,
  (id, _, onCleanup) => {
    if (!id) return
    let stopped = false
    let pending = false
    async function refresh() {
      if (pending || busy.value || document.hidden) return
      pending = true
      try {
        const response = await resellerAPI.managementProfile()
        if (stopped || busy.value || domain.value?.id !== id) return
        current.value = response.data.data
        state.value.verified = !!domain.value && isStorefrontReady(domain.value)
        if (state.value.verified) notice.value = ''
      } catch {
        // A temporary network error can be retried on the next tick.
      } finally {
        pending = false
      }
    }
    const timer = window.setInterval(refresh, 5000)
    document.addEventListener('visibilitychange', refresh)
    onCleanup(() => {
      stopped = true
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', refresh)
    })
    void refresh()
  })
async function upload(file:File,field:'logo'|'favicon'){
  if(busy.value)return
  busy.value=true
  try{
    const url=(await resellerAPI.uploadImage(file)).data.data?.url
    if(!url)throw new Error(t('personalCenter.reseller.siteConfig.uploadFailed'))
    state.value[field]=url;notice.value=''
  }catch(error){failure(error)}finally{busy.value=false}
}
onMounted(initialize)
</script>
