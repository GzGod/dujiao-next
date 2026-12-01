<template>
  <section class="gm-inline" :aria-label="t('payment.inlineGmCashier')">
    <div class="gm-inline__controls">
      <div class="gm-inline__network-picker">
        <button type="button" class="gm-inline__network-trigger" :aria-expanded="networkMenu" @click="networkMenu = !networkMenu"><span class="gm-inline__chain-dot" :style="{background: chainColor(network)}" /><span class="gm-inline__network-label">{{ networkName(network) }}</span><span class="gm-inline__network-tag">切换网络</span><ChevronDown :size="14" class="gm-inline__chevron" :class="{ 'is-open': networkMenu }" /></button>
        <div v-if="networkMenu" class="gm-inline__network-menu"><button v-for="asset in assets" :key="asset.network" type="button" :aria-pressed="network === asset.network" @click="pickNetwork(asset.network)"><span class="gm-inline__chain-dot" :style="{background:chainColor(asset.network)}" />{{ networkName(asset.network) }}<Check v-if="network===asset.network" :size="13" /></button></div>
      </div>
      <div class="gm-inline__tokens" :aria-label="t('gmInline.token')"><button v-for="item in tokens" :key="item" type="button" :aria-pressed="token===item" :disabled="busy" @click="token=item"><img :src="'/images/payments/'+item.toLowerCase()+'.svg'" alt="" />{{ item }}</button></div>
    </div>
    <Transition name="gm-content" mode="out-in">
      <div v-if="selected && network===selected.network && token===selected.token" key="payment" class="gm-inline__payment">
        <div class="gm-inline__amount"><span>{{ t('gmInline.exactAmount') }}</span><strong>{{ selected.actual_amount }}<small>{{ selected.token }}</small></strong></div>
        <div class="gm-inline__qr-wrap"><img v-if="qr" class="gm-inline__qr" @contextmenu.prevent="emit('gesture', $event)" @dragstart.prevent="emit('gesture', $event)" :src="qr" :alt="t('gmInline.qr')" /><span class="gm-inline__scan-line" aria-hidden="true" /></div>
        <p class="gm-inline__route"><span class="gm-inline__chain-dot" :style="{background:chainColor(selected.network)}" />{{ networkName(selected.network) }} · {{ selected.token }}</p>
        <button type="button" class="gm-inline__address" @click="copy" :aria-label="t('payment.copyWalletAddress')"><code>{{ selected.receive_address }}</code><Check v-if="copied" :size="15" /><Copy v-else :size="15" /></button>
        <div class="gm-inline__source"><button type="button" :aria-pressed="source==='wallet'" @click="source='wallet'">{{ t('gmInline.wallet') }}</button><span>·</span><button type="button" :aria-pressed="source==='exchange'" @click="source='exchange'">{{ t('gmInline.exchange') }}</button></div>
        <p class="gm-inline__note" :class="{'gm-inline__note--exchange':source==='exchange'}">{{ t(source==='exchange'?'gmInline.exchangeHint':'gmInline.walletHint') }}</p>
      </div>
      <div v-else key="selection" class="gm-inline__intro">
        <h3>{{ t('gmInline.selectTitle') }}</h3>
        <div class="gm-inline__net-grid" role="radiogroup" :aria-label="t('gmInline.selectTitle')">
          <button
            v-for="asset in assets"
            :key="asset.network"
            type="button"
            class="gm-inline__net-card"
            :class="{ 'is-selected': network === asset.network }"
            :aria-pressed="network === asset.network"
            @click="pickNetwork(asset.network)"
          >
            <span class="gm-inline__net-logo" v-html="chainLogoSvg(asset.network)" />
            <span class="gm-inline__net-name">{{ networkName(asset.network) }}</span>
            <Check v-if="network === asset.network" :size="14" class="gm-inline__net-check" />
          </button>
        </div>
        <button type="button" class="x-btn x-btn--primary gm-inline__confirm" :disabled="busy || !network || !token" @click="choose">{{ t(busy?'common.loading':'gmInline.getAddress') }}<ArrowRight :size="15" /></button>
      </div>
    </Transition>

    <p v-if="error" role="alert" class="gm-inline__error">{{ error }} <button type="button" @click="load">{{ t('gmInline.retry') }}</button></p>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { ChevronDown, Check, Copy, ArrowRight } from 'lucide-vue-next'
import { gmCashierAPI } from '../../../api/order'
const props = defineProps<{orderNo:string;guest:boolean;email:string;password:string}>()
const emit = defineEmits<{ready:[]; gesture:[event: Event]}>()
const { t } = useI18n()
let disposed = false
onBeforeUnmount(() => { disposed = true })
const assets = ref<{network:string;tokens:string[]}[]>([])
const network=ref(''), token=ref(''), busy=ref(false),error=ref(''),qr=ref(''),copied=ref(false)
const selected=ref<any>(null), source=ref('wallet')
const networkMenu=ref(false)
const pickNetwork=(value:string)=>{network.value=value;token.value=tokens.value.includes(token.value)?token.value:(tokens.value[0] || '');networkMenu.value=false}
const chainColor=(value:string)=>({base:'#0052ff',binance:'#f0b90b',bsc:'#f0b90b',ethereum:'#627eea',eth:'#627eea',tron:'#ef0027',polygon:'#8247e5',arbitrum:'#28a0f0',optimism:'#ff0420',solana:'#14f195'}[String(value||'').toLowerCase()] || '#7e8ba5')
const chainLogoSvg=(value:string)=>{
  const k = String(value||'').toLowerCase()
  if (k === 'base') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#0052FF"/><path d="M16 25.5a9.5 9.5 0 1 0-9.36-7.9h11.86v-3.2H6.64A9.5 9.5 0 0 0 16 25.5Z" fill="#fff"/></svg>`
  if (k === 'binance' || k === 'bsc') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#F0B90B"/><path d="M16 7.5l3.1 3.1-5.6 5.6-3.1-3.1L16 7.5zm0 17l-3.1-3.1 5.6-5.6 3.1 3.1-5.6 5.6zm-8.5-8.5l2.5-2.5 2.5 2.5-2.5 2.5-2.5-2.5zm17 0l-2.5 2.5-2.5-2.5 2.5-2.5 2.5 2.5zm-8.5-2.3l2.3 2.3-2.3 2.3-2.3-2.3 2.3-2.3z" fill="#fff"/></svg>`
  if (k === 'tron' || k === 'trc20') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#EF0027"/><path d="M8.5 9.5l15.4 2.8-8.2 12.2L8.5 9.5zm2.4 1.8l5 9.8 5.2-7.8-10.2-2z" fill="#fff"/></svg>`
  if (k === 'ethereum' || k === 'eth' || k === 'erc20') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#627EEA"/><path d="M16 6.5v7l5.9 2.6L16 6.5z" fill="#fff" fill-opacity=".65"/><path d="M16 6.5L10.1 16.1l5.9-2.6v-7z" fill="#fff"/><path d="M16 20.8v4.7l5.9-8.2-5.9 3.5z" fill="#fff" fill-opacity=".65"/><path d="M16 25.5v-4.7l-5.9-3.5 5.9 8.2z" fill="#fff"/><path d="M16 19.6l5.9-3.5L16 13.5v6.1z" fill="#fff" fill-opacity=".25"/><path d="M10.1 16.1l5.9 3.5v-6.1l-5.9 2.6z" fill="#fff" fill-opacity=".6"/></svg>`
  if (k === 'polygon' || k === 'matic') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#8247E5"/><path d="M21 12.6c-.4-.2-.9-.2-1.3 0l-2.9 1.7-2 1.1-2.9 1.7c-.4.2-.9.2-1.3 0l-2.2-1.3c-.4-.2-.6-.6-.6-1.1v-2.6c0-.4.2-.9.6-1.1l2.2-1.3c.4-.2.9-.2 1.3 0l2.2 1.3c.4.2.6.6.6 1.1v1.7l2-1.1v-1.7c0-.4-.2-.9-.6-1.1l-4.2-2.4c-.4-.2-.9-.2-1.3 0L6.4 9c-.4.2-.6.6-.6 1.1v4.8c0 .4.2.9.6 1.1l4.2 2.4c.4.2.9.2 1.3 0l2.9-1.7 2-1.1 2.9-1.7c.4-.2.9-.2 1.3 0l2.2 1.3c.4.2.6.6.6 1.1v2.6c0 .4-.2.9-.6 1.1l-2.2 1.3c-.4.2-.9.2-1.3 0l-2.2-1.3c-.4-.2-.6-.6-.6-1.1v-1.7l-2 1.1v1.7c0 .4.2.9.6 1.1l4.2 2.4c.4.2.9.2 1.3 0l4.2-2.4c.4-.2.6-.6.6-1.1v-4.8c0-.4-.2-.9-.6-1.1L21 12.6z" fill="#fff"/></svg>`
  if (k === 'arbitrum' || k === 'arb') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#213147"/><path d="M16 6l8.5 4.9v9.8L16 25.6l-8.5-4.9v-9.8L16 6z" fill="none" stroke="#96BEDC" stroke-width="1.6"/><path d="M17.4 11.2l4.2 11.4-2.4 1.4-3.1-8.5-2.6 7.1-2.3-1.3 4.1-10.1h2.1z" fill="#28A0F0"/></svg>`
  if (k === 'optimism' || k === 'op') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#FF0420"/><text x="16" y="20.5" text-anchor="middle" fill="#fff" font-family="-apple-system,sans-serif" font-size="12" font-weight="900" font-style="italic">OP</text></svg>`
  if (k === 'solana' || k === 'sol') return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="#111827"/><path d="M9.5 11.5h11.5l1.5-2H11l-1.5 2zm0 5.5h13l-1.5-2H9.5l1.5 2zm13 3.5H11l-1.5 2h11.5l1.5-2z" fill="#14F195"/></svg>`
  return `<svg viewBox="0 0 32 32" width="22" height="22"><circle cx="16" cy="16" r="16" fill="${chainColor(value)}"/></svg>`
}
const tokens=computed(()=>assets.value.find(a=>a.network===network.value)?.tokens || [])
const auth=()=>props.guest?{email:props.email,order_password:props.password}:undefined
const networkName=(n:string)=>({binance:'BNB Smart Chain',bsc:'BNB Smart Chain',base:'Base',ethereum:'Ethereum',eth:'Ethereum',tron:'TRON',polygon:'Polygon',arbitrum:'Arbitrum',optimism:'Optimism'}[n] || n)
const apply=async(data:any)=>{
 assets.value=(data.supported_assets || []).map((a:any)=>({...a,tokens:(a.tokens||[]).filter((v:string)=>['USDT','USDC'].includes(v))})).filter((a:any)=>a.tokens.length)
 if (disposed) return
 const o=data.order
 if (o && o.status===1 && o.receive_address && Number(o.actual_amount)>0 && ['USDT','USDC'].includes(o.token)) {
  const image=await QRCode.toDataURL(String(o.receive_address),{width:280,margin:2,errorCorrectionLevel:'M'})
  if (disposed) return
  selected.value=o;qr.value=image;network.value=o.network;token.value=o.token
 } else {selected.value=null;qr.value='';network.value=assets.value[0]?.network || '';token.value=tokens.value[0] || ''}
}
const load=async()=>{if(busy.value)return;busy.value=true;error.value='';try{await apply((await gmCashierAPI.load(props.orderNo,auth())).data.data)}catch{error.value=t('gmInline.failed')}finally{busy.value=false;emit('ready')}}
const choose=async()=>{if(busy.value)return;busy.value=true;error.value='';selected.value=null;qr.value='';try{await apply((await gmCashierAPI.select(props.orderNo,network.value,token.value,auth())).data.data)}catch{error.value=t('gmInline.failed')}finally{busy.value=false;emit('ready')}}
const copy=async()=>{try{await navigator.clipboard.writeText(selected.value.receive_address);copied.value=true}catch{copied.value=false}}
onMounted(load)
</script>
<style scoped>
.gm-inline{display:flex;flex:1;min-height:0;width:100%;flex-direction:column;align-items:stretch;gap:10px;padding:4px 0;color:var(--x-ink);position:relative}
.gm-inline__controls{display:flex;align-items:center;justify-content:space-between;gap:8px;position:relative;z-index:4}
.gm-inline__network-picker{position:relative;min-width:0}
.gm-inline__network-trigger{display:inline-flex;align-items:center;gap:7px;border:1.5px solid var(--x-blue);background:var(--x-blue-soft);border-radius:10px;padding:7px 11px;font-size:12.5px;color:var(--x-ink);font-weight:700;cursor:pointer;white-space:nowrap;transition:all .18s ease;box-shadow:0 2px 8px rgba(0,113,227,0.12)}
.gm-inline__network-trigger:hover{filter:brightness(0.97);box-shadow:0 4px 12px rgba(0,113,227,0.2)}
.gm-inline__network-tag{font-size:10px;font-weight:700;padding:2px 6px;border-radius:999px;background:var(--x-blue);color:#fff;letter-spacing:0.2px}
.gm-inline__chevron{color:var(--x-blue);transition:transform .2s ease}
.gm-inline__chevron.is-open{transform:rotate(180deg)}
.gm-inline__chain-dot{display:inline-block;width:9px;height:9px;border-radius:50%;flex:none;box-shadow:0 0 0 2px rgba(255,255,255,0.65)}
.gm-inline__network-menu{position:absolute;top:100%;left:0;min-width:185px;max-height:210px;overflow:auto;padding:5px;background:var(--x-bg);border:1px solid var(--x-line);border-radius:12px;box-shadow:0 12px 30px #0002}.gm-inline__network-menu button{display:flex;align-items:center;gap:8px;width:100%;padding:10px;border:0;background:transparent;text-align:left;font-size:12px;color:var(--x-ink);border-radius:7px;cursor:pointer}.gm-inline__network-menu button:hover,.gm-inline__network-menu button[aria-pressed=true]{background:var(--x-blue-soft)}.gm-inline__network-menu svg{margin-left:auto}
.gm-inline__tokens{display:flex;gap:2px;border-bottom:1px solid var(--x-line);flex:none}.gm-inline__tokens button{display:flex;gap:5px;align-items:center;font-size:11px;font-weight:600;padding:8px 7px;border:0;border-bottom:2px solid transparent;background:transparent;color:var(--x-ink-4);cursor:pointer}.gm-inline__tokens img{width:17px;height:17px}.gm-inline__tokens button[aria-pressed=true]{border-bottom-color:var(--x-blue);color:var(--x-ink)}
.gm-inline__payment{display:flex;flex-direction:column;align-items:center;gap:8px}.gm-inline__amount{display:grid;text-align:center;gap:2px;margin-top:4px}.gm-inline__amount>span{font-size:10px;color:var(--x-ink-4)}.gm-inline__amount strong{font-size:30px;line-height:1.3;letter-spacing:-1.1px;font-variant-numeric:tabular-nums;font-weight:650}.gm-inline__amount small{font-size:12px;letter-spacing:0;margin-left:6px;font-weight:550;color:var(--x-ink-3)}
.gm-inline__qr-wrap{position:relative;display:grid;place-items:center;background:#fff;padding:8px;border-radius:10px}.gm-inline__qr{display:block;width:min(145px,22dvh);height:auto}.gm-inline__route{display:flex;align-items:center;gap:5px;font-size:10px;color:var(--x-ink-3);margin:0}.gm-inline__address{display:flex;align-items:center;gap:10px;max-width:100%;width:100%;border:0;border-bottom:1px solid var(--x-line);padding:7px 0 10px;background:transparent;color:var(--x-ink-2);cursor:pointer}.gm-inline__address code{font-size:10px;overflow-wrap:anywhere;min-width:0;flex:1;line-height:1.5;text-align:center}.gm-inline__address svg{flex:none;color:var(--x-blue)}
.gm-inline__source{display:flex;align-items:center;gap:8px;font-size:10px;color:var(--x-ink-4);margin-top:2px}.gm-inline__source button{border:0;background:transparent;color:var(--x-ink-4);font-size:10px;padding:3px;cursor:pointer}.gm-inline__source button[aria-pressed=true]{color:var(--x-ink);font-weight:650}.gm-inline__note{font-size:10px;line-height:1.6;margin:0;text-align:center;color:var(--x-ink-4)}.gm-inline__note--exchange{color:#b87816;font-weight:600}.gm-inline__error{color:#c74747;font-size:12px}
.gm-inline__intro{display:flex;flex:1;min-height:270px;flex-direction:column;align-items:center;justify-content:center;text-align:center;gap:12px}.gm-inline__intro h3{font-size:18px;margin:8px 0 0;font-weight:600;letter-spacing:-.3px}.gm-inline__intro p{font-size:12px;line-height:1.7;color:var(--x-ink-4);max-width:220px;margin:0}.gm-inline__coin-art{display:flex;padding-right:12px;align-items:center}.gm-inline__coin-art img{width:54px;height:54px;filter:drop-shadow(0 8px 12px #0001)}.gm-inline__coin-art img+img{margin-left:-12px;transform:translateY(8px)}.gm-inline__confirm{margin-top:12px;display:flex;align-items:center;justify-content:center;gap:16px;font-size:12px;width:100%;min-height:40px}.gm-inline__update{position:absolute;bottom:0;left:0;right:0;font-size:12px;z-index:3}
.gm-content-enter-active,.gm-content-leave-active{transition:opacity .24s ease,transform .24s ease}.gm-content-enter-from{opacity:0;transform:translateY(8px)}.gm-content-leave-to{opacity:0;transform:translateY(-5px)}
@media(max-height:720px){.gm-inline__payment{gap:5px}.gm-inline__amount strong{font-size:25px}.gm-inline__qr{width:140px}.gm-inline__intro{min-height:240px}}
@media(prefers-reduced-motion:reduce){.gm-content-enter-active,.gm-content-leave-active{transition:none}}
</style>

<style scoped>
.gm-inline { flex: 1 1 0%; min-height: 0; gap: 7px; }
.gm-inline__controls { flex: none; }
.gm-inline__payment { flex: 1 1 0%; min-height: 0; gap: 6px; }
.gm-inline__amount, .gm-inline__route, .gm-inline__address, .gm-inline__source, .gm-inline__note { flex: none; }
.gm-inline__amount { margin-top: 0; }
.gm-inline__amount strong { font-size: 28px; }
.gm-inline__qr-wrap { flex: 1 1 130px; min-height: 72px; max-height: 160px; width: 160px; background: transparent; padding: 0; }
.gm-inline__qr { width: auto; height: 100%; max-width: 100%; object-fit: contain; border-radius: 8px; }
.gm-inline__address { padding: 5px 0 7px; }
.gm-inline__source { margin: 0; }
.gm-inline__note { width: 100%; line-height: 1.55; font-size: 11px; padding-top: 2px; }
.gm-inline__intro { min-height: 0; }
</style>

<style scoped>
.gm-inline__qr-wrap { position:relative; overflow:hidden; isolation:isolate; flex:1 1 140px; width:100%; min-height:72px; max-height:160px; }
.gm-inline__qr { position:absolute; inset:0; display:block; width:100%; height:100%; max-width:100%; max-height:100%; object-fit:contain; border-radius:0; }
.gm-inline__route { position:relative; margin:0; padding-top:2px; line-height:16px; }
.gm-inline__address { position:relative; z-index:1; min-height:32px; flex:none; }
</style>

<style scoped>
.gm-inline__qr-wrap { min-height:128px; }
</style>

<style scoped>
/* Reserve the same two-line footprint for both sources, keeping the QR stable. */
.gm-inline__note { color:var(--x-ink-4); font-size:11px; line-height:17px; min-height:36px; height:36px; padding-top:2px; margin:0; display:flex; align-items:flex-start; justify-content:center; text-wrap:pretty; }
.gm-inline__note--exchange { color:#dc3545; font-weight:600; }
.gm-inline__qr-wrap { flex:0 0 140px; min-height:140px; max-height:140px; }
.gm-inline__net-grid { display:grid; grid-template-columns:repeat(2, minmax(0, 1fr)); gap:8px; width:100%; margin:4px 0 6px; }
.gm-inline__net-card { display:flex; align-items:center; gap:8px; padding:10px 11px; border-radius:12px; border:1.5px solid var(--x-line); background:var(--x-surface-soft, rgba(127,127,127,0.06)); color:var(--x-ink); font-size:12px; font-weight:600; cursor:pointer; text-align:left; transition:all .18s ease; }
.gm-inline__net-card:hover { border-color:var(--x-blue); background:var(--x-blue-soft); }
.gm-inline__net-card.is-selected { border-color:var(--x-blue); background:var(--x-blue-soft); box-shadow:0 0 0 1px var(--x-blue); }
.gm-inline__net-logo { display:inline-flex; align-items:center; justify-content:center; width:22px; height:22px; flex:none; }
.gm-inline__net-name { flex:1; min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.gm-inline__net-check { color:var(--x-blue); flex:none; }
</style>
