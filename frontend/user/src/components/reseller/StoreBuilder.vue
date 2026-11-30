<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, ArrowRight, Check, Copy, Globe2, Monitor, Moon, RotateCcw, Sun, Upload } from 'lucide-vue-next'
import { useTheme } from '../../utils/theme'
import XgaiProductCard from '../../templates/xgai/components/XgaiProductCard.vue'

const text = {
 'zh-CN': ['分站工作台','建站向导','店铺外观','商品与售价','连接域名','店铺已就绪','审批已通过 · 本地演示','给店铺取个名字，选一个品牌色。','选择要上架的商品，设置客户看到的价格。','申请时填写的域名已带入。请在域名服务商添加这两条记录。','店铺名称','主题色','店铺 Logo','更换图片','恢复默认','继续','上一步','店铺预览','重新体验','可选套餐','已保存到本机','复制','已复制','模拟解析生效','正在验证…','域名已验证，HTTPS 已就绪','完成建站','域名、外观和商品已经配置完成。','查看店铺','返回工作台','售价','购买仅在正式店铺开放','请使用 500 KB 以内的 PNG、JPEG 或 WebP 图片。','明暗模式','这是本地演示，DNS 记录和商品价格均为示例。','已上架商品','编辑店铺','暂无上架商品','收起预览','展开预览'],
 'zh-TW': ['分站工作台','建站精靈','商店外觀','商品與售價','連結網域','商店已就緒','審核已通過 · 本機示範','為商店命名，選擇品牌色。','選擇上架商品，設定顧客看到的價格。','已帶入申請網域。請在網域服務商新增這兩筆記錄。','商店名稱','主題色','商店 Logo','更換圖片','恢復預設','繼續','上一步','商店預覽','重新體驗','可選方案','已儲存至本機','複製','已複製','模擬解析生效','驗證中…','網域已驗證，HTTPS 已就緒','完成建站','網域、外觀和商品已設定完成。','查看商店','返回工作台','售價','購買僅在正式商店開放','請使用 500 KB 以內的 PNG、JPEG 或 WebP 圖片。','明暗模式','這是本機示範，DNS 記錄和商品價格均為範例。','已上架商品','編輯商店','暫無上架商品','收合預覽','展開預覽'],
 'en-US': ['Partner workspace','Store setup','Store appearance','Products & prices','Connect domain','Your store is ready','Approved · Local demo','Name your store and choose a brand color.','Choose the products to list and set their retail prices.','Your application domain is already here. Add these two records at your DNS provider.','Store name','Brand color','Store logo','Upload image','Use default','Continue','Back','Store preview','Restart demo','Available plans','Saved locally','Copy','Copied','Simulate DNS verification','Verifying…','Domain verified and HTTPS ready','Finish setup','Your domain, appearance and products are configured.','View store','Back to workspace','Retail price','Purchasing is available in the live store only','Use a PNG, JPEG or WebP image under 500 KB.','Toggle theme','Local demo. DNS records and prices are examples.','Listed products','Edit store','No products listed','Hide preview','Show preview']
}
const lang=defineModel<keyof typeof text>('lang',{required:true})
const faviconLabel=computed(()=>({'zh-CN':'浏览器标签图标','zh-TW':'瀏覽器分頁圖示','en-US':'Browser tab icon'})[lang.value])
const t=(i:number)=>text[lang.value][i] || ""
const colors=['#0071e3','#7946c7','#147a63','#a53c56','#e35724','#ad7100','#06889e','#484caa','#cc3985','#384350']
const labels = {
 'zh-CN': {custom:'自选颜色',cost:'我的拿货价'},
 'zh-TW': {custom:'自選顏色',cost:'我的進貨價'},
 'en-US': {custom:'Custom color',cost:'My supply price'}
}

const props = defineProps<{
  domain: string
  records: {type:string;host:string;value:string}[]
  busy: boolean
  demo?: boolean
}>()
const emit = defineEmits<{
  advance: []; verify: []; reset: []; workspace: []; bindDomain: [domain: string]
  upload: [file:File,field:'logo'|'favicon']
}>()
const state = defineModel<{
  step:number; name:string; color:string; logo:string; favicon:string; verified:boolean
  products:{key:string;title:string;listed:boolean;price:number;cost:string}[]
}>({required:true})
const note = defineModel<string>('note',{required:true})
const approved={'zh-CN':'审批已通过','zh-TW':'審核已通過','en-US':'Approved'}
const checkLabel={'zh-CN':'检查域名状态','zh-TW':'檢查網域狀態','en-US':'Check domain status'}
const {theme,toggleTheme}=useTheme()
const dark=computed(()=>theme.value==='dark')
const wide=ref(false),workspace=ref(false),mobilePreview=ref(false),copied=ref('')
const steps=computed(()=>[t(2),t(3),t(4)])
const listed=computed(()=>state.value.products.filter(p=>p.listed))
const valid=computed(()=>[!!state.value.name.trim(),listed.value.length>0 && listed.value.every(p=>Number.isFinite(p.price)&&p.price>0),state.value.verified][state.value.step])
const platformLogo=computed(()=>dark.value?'/brand/xuegaoai-horizontal-dark-0333e3dc29.svg':'/brand/xuegaoai-horizontal-04f33b87fb.svg')
const logo=computed(()=>state.value.logo || platformLogo.value)
function reset(){workspace.value=false;wide.value=false;emit('reset')}
function advance(){if(valid.value && !props.busy)emit('advance')}
const domainInput=ref('')
function verify(){emit('verify')}
function submitBindDomain(){const v=domainInput.value.trim();if(!v)return;emit('bindDomain',v)}
function returnToWorkspace(){if(props.demo){workspace.value=!workspace.value;if(!workspace.value)state.value.step=0}else emit('workspace')}
function upload(e:Event,field:'logo'|'favicon'='logo'){
  const input=e.target as HTMLInputElement,file=input.files?.[0];input.value=''
  if(!file)return
  if(!['image/png','image/jpeg','image/webp'].includes(file.type)||file.size>500000){note.value=t(32);return}
  emit('upload',file,field)
}
async function copy(type:string,value:string){await navigator.clipboard.writeText(value);copied.value=type}
</script>
<template>
<div class="xgai-scope builder" :style="{'--accent':state.color}">
<header><div class="top"><img :src="platformLogo" alt="xuegaoAI"><span class="sep">/</span><b>{{t(0)}}</b><div class="tools"><select v-model="lang" aria-label="Language"><option>zh-CN</option><option>zh-TW</option><option>en-US</option></select><button :aria-label="t(33)" @click="toggleTheme"><Sun v-if="dark"/><Moon v-else/></button></div></div></header>
<main>

<div class="heading"><div><div class="status"><i/>{{demo?t(6):approved[lang]}}</div><h1>{{t(workspace?0:state.step<3?1:5)}}</h1></div><button v-if="demo" class="quiet" @click="reset"><RotateCcw/>{{t(18)}}</button></div>
<div class="layout" :class="{expanded:wide}">
<section v-if="!wide" class="panel">
<nav v-if="state.step<3"><button v-for="(label,i) in steps" :key="i" :disabled="i>state.step || busy" :class="{active:i===state.step}" @click="state.step=i"><span><Check v-if="i<state.step"/><template v-else>{{i+1}}</template></span>{{label}}</button></nav>
<div class="content" :key="state.step">
<h2>{{workspace?state.name:t(state.step<3?state.step+2:5)}}</h2><p class="lead">{{t(state.step<3?7+state.step:27)}}</p>
<template v-if="state.step===0">
<label class="field">{{t(10)}}<input v-model="state.name" maxlength="120" required></label>
<div class="field">{{t(11)}}<div class="swatches"><button v-for="c in colors" :aria-label="c" :aria-pressed="state.color===c" :style="{background:c}" @click="state.color=c"><Check v-if="state.color===c"/></button><label class="customColor"><input type="color" v-model="state.color" :aria-label="labels[lang].custom">{{labels[lang].custom}} <code>{{state.color}}</code></label></div></div>
<div class="field">{{t(12)}}<div class="upload"><img :src="logo" alt="Logo"><label class="uploadBtn"><Upload/>{{t(13)}}<input type="file" accept="image/png,image/jpeg,image/webp" :disabled="busy" @change="upload($event)"></label><button v-if="state.logo" class="quiet" @click="state.logo=''">{{t(14)}}</button></div></div>
<div class="field">{{faviconLabel}}<div class="upload"><img :src="state.favicon || '/favicon.svg'" style="height:24px" alt=""><label class="uploadBtn"><Upload/>{{t(13)}}<input type="file" accept="image/png,image/jpeg,image/webp" :disabled="busy" @change="upload($event,'favicon')"></label><button v-if="state.favicon" class="quiet" @click="state.favicon=''">{{t(14)}}</button></div></div>
</template>
<template v-else-if="state.step===1"><div v-for="p in state.products" :key="p.key" class="row"><div><label><input type="checkbox" v-model="p.listed"> {{p.title}}</label><small class="cost">{{labels[lang].cost}} · ¥{{p.cost}}</small></div><label class="price">{{t(30)}} ¥ <input type="number" min=".01" step=".01" :disabled="!p.listed" v-model.number="p.price"></label></div></template>
<template v-else-if="state.step===2"><template v-if="domain || demo"><div class="domain"><Globe2/>{{domain}}</div><div class="dns" v-for="r in records" :key="r.type"><b>{{r.type}}</b><div><small>{{r.host}}</small><code>{{r.value}}</code></div><button :aria-label="t(21)" @click="copy(r.type,r.value)"><Check v-if="copied===r.type"/><Copy v-else/></button></div><button class="check" :disabled="busy || state.verified" @click="verify">{{!demo && !busy && !state.verified ? checkLabel[lang] : t(state.verified?25:busy?24:23)}}</button><small v-if="demo">{{t(34)}}</small></template><div v-else style="display:flex;flex-direction:column;gap:10px;margin:8px 0;"><input v-model="domainInput" type="text" placeholder="请输入要绑定的域名，如 shop.yourdomain.com" :disabled="busy" style="width:100%;padding:10px 12px;border:1px solid var(--x-line-strong,#d1d5db);border-radius:10px;font-size:13px;background:transparent;" @keyup.enter="submitBindDomain" /><button class="check" type="button" :disabled="busy || !domainInput.trim()" @click="submitBindDomain">{{busy ? t(24) : '绑定域名并生成 DNS'}}</button></div></template>
<template v-else><div class="row"><Globe2/>{{domain}}<Check/></div><div class="row">{{t(35)}}<b>{{listed.length}}</b></div></template>
<p v-if="note" role="status">{{note}}</p>
</div>
<footer><button v-if="state.step>0 && state.step<3" class="quiet" :disabled="busy" @click="state.step--"><ArrowLeft/>{{t(16)}}</button><button v-else-if="state.step===3" class="quiet" @click="returnToWorkspace">{{t(workspace?36:29)}}</button><small v-else>{{demo?t(20):domain}}</small><button v-if="state.step<3" class="primary" :disabled="!valid || busy" @click="advance">{{t(state.step===2?26:15)}}<ArrowRight/></button><button v-else class="primary" @click="wide=true">{{t(28)}}<ArrowRight/></button></footer>
</section>
<aside><button class="previewTitle" @click="mobilePreview=!mobilePreview"><Monitor/>{{t(17)}} <span>{{domain}}</span></button><div class="window" :class="{mobileOpen:mobilePreview||wide||state.step===3}">
<div class="browser"><i/><i/><i/><span><img :src="state.favicon || '/favicon.svg'" width="16" height="16" alt="">{{domain}}</span></div><div class="store" :style="{'--x-blue':state.color,'--x-blue-strong':state.color}"><div class="storeHead"><img :src="logo" alt="Logo"><b>{{state.name}}</b></div><h3>{{t(19)}}</h3><div class="catalog"><XgaiProductCard v-for="p in listed" :key="p.key" :product="{slug:p.title,title:{'zh-CN':p.title,'zh-TW':p.title,'en-US':p.title},price_amount:p.price}" @buy="note=t(31)"/></div><p v-if="!listed.length">{{t(37)}}</p><p v-if="wide && note">{{note}}</p></div></div><button v-if="wide" class="quiet" @click="wide=false;workspace=true">{{t(29)}}</button></aside>
</div></main></div></template>
<style scoped>
.builder{min-height:100vh;background:var(--x-bg);color:var(--x-ink);font-family:var(--x-font)}header{border-bottom:1px solid var(--x-line);background:var(--x-surface)}.top,main{max-width:1240px;margin:auto;padding:0 4vw}.top{display:flex;align-items:center;height:70px;gap:17px;font-size:14px}.top img{width:122px;height:33px;object-fit:contain}.sep{color:var(--x-ink-4)}.tools{margin-left:auto;display:flex;gap:12px;align-items:center}.tools select{background:transparent;color:inherit}.tools button,button,.uploadBtn{cursor:pointer}.builder svg{width:17px;height:17px}.crumb,.quiet,.status,.previewTitle,.uploadBtn,.domain,.primary,.check,.row,footer,.upload,.price,.previewTitle span{display:flex;align-items:center;gap:8px}.crumb,small,.quiet,.lead,.previewTitle span{color:var(--x-ink-3)}.crumb{font-size:12px;margin:32px 0 20px}.crumb svg{width:12px}.heading{display:flex;align-items:flex-end;justify-content:space-between;margin-bottom:26px}.status{font-size:12px;font-weight:650;color:var(--x-green)}.status i{background:currentColor;width:7px;height:7px;border-radius:50%}h1,h2,h3{font-weight:720;letter-spacing:-.04em}h1{font-size:clamp(32px,4vw,49px);line-height:1.25;margin:7px 0 0}h2{font-size:26px}h3{font-size:24px;margin:24px 0 16px}.quiet{font-size:13px}.layout{display:grid;grid-template-columns:minmax(0,1.06fr) minmax(0,.94fr);gap:28px;align-items:start}.panel,.window{border:1px solid var(--x-line-strong);border-radius:20px;overflow:hidden;background:var(--x-surface);box-shadow:var(--x-shadow-sm)}nav{display:flex;padding:18px 24px;gap:18px;border-bottom:1px solid var(--x-line)}nav button{display:flex;align-items:center;gap:6px;font-size:13px;font-weight:600;color:var(--x-ink-3)}nav button span{display:grid;place-items:center;border-radius:50%;width:22px;height:22px;background:var(--x-bg-alt);font-size:11px}nav button.active{color:var(--x-ink)}nav button.active span,.primary{background:var(--x-ink);color:var(--x-surface)}.content{padding:26px 28px;min-height:355px;animation:appear .22s ease-out}.lead{font-size:14px;margin:5px 0 22px}.field{display:block;font-size:13px;font-weight:650;margin:17px 0}.field>input,.price input{display:block;background:var(--x-bg);border:1px solid var(--x-line-strong);border-radius:9px;padding:9px 12px;font:inherit;margin-top:6px;width:100%}.swatches{display:flex;gap:10px;margin:8px 0}.swatches button{width:30px;height:30px;border-radius:50%;display:grid;place-items:center;color:white}.swatches [aria-pressed=true]{outline:2px solid var(--accent);outline-offset:2px}.upload{margin-top:8px;flex-wrap:wrap}.upload img{width:95px;height:30px;object-fit:contain}.uploadBtn,.check{position:relative;border:1px solid var(--x-line-strong);border-radius:8px;padding:7px 10px;font-size:12px}.uploadBtn input{position:absolute;inset:0;opacity:0;width:100%;cursor:pointer}.row,.dns{border-bottom:1px solid var(--x-line);padding:14px 0;justify-content:space-between}.row label{display:flex;align-items:center;gap:8px}.price{font-size:12px}.price input{width:78px;margin:0}.domain{font-weight:650}.dns{display:grid;grid-template-columns:35px 1fr auto;align-items:center;gap:8px}.dns small,.dns code{display:block;overflow-wrap:anywhere}.check{margin:16px 0 8px}.primary{border-radius:30px;padding:10px 20px;font-size:14px;font-weight:650}.builder button:disabled{cursor:default}.primary:disabled{opacity:.4}footer{justify-content:space-between;border-top:1px solid var(--x-line);padding:16px 28px}small{font-size:12px}.previewTitle{width:100%;padding:0 3px 11px;text-align:left;font-weight:650;font-size:13px}.previewTitle span{margin-left:auto;font-size:11px}.browser{display:flex;align-items:center;gap:5px;padding:10px 14px;background:var(--x-bg-alt);border-bottom:1px solid var(--x-line)}.browser i{width:6px;height:6px;border-radius:50%;background:var(--x-ink-4);opacity:.52}.browser span{display:flex;align-items:center;justify-content:center;gap:5px;flex:1;font-size:11px;color:var(--x-ink-3)}.browser svg{width:11px;height:11px}.store{padding:22px;background:var(--x-bg)}.storeHead{display:flex;align-items:center;justify-content:space-between;gap:12px;border-bottom:2px solid var(--accent);padding-bottom:14px}.storeHead img{height:25px;max-width:120px;object-fit:contain}.storeHead b{overflow-wrap:anywhere}.catalog{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.catalog :deep(.xpc){width:100%;min-width:0;height:auto;min-height:165px;padding:12px}.catalog :deep(.xpc__name b){font-size:14px}.catalog :deep(.xpc__icon){width:32px;height:32px}.catalog :deep(.xpc__price strong){font-size:24px}.catalog :deep(.xpc__cta){font-size:12px}.expanded{grid-template-columns:1fr}.expanded .catalog{grid-template-columns:repeat(auto-fit,minmax(180px,1fr))}@keyframes appear{from{opacity:.6;transform:translateY(4px)}to{opacity:1;transform:none}}@media(max-width:800px){.layout{grid-template-columns:1fr}.content{min-height:0}.window:not(.mobileOpen){display:none}.previewTitle:after{content:'⌄'}.crumb{margin-top:18px}nav{gap:10px;padding:15px}.top{gap:9px}.content,footer{padding:18px}.top img{width:94px}.layout{padding-bottom:30px}}@media(prefers-reduced-motion:reduce){.content{animation:none}}
.builder{display:block}.builder main{padding-top:14px}.top{height:52px}.heading{align-items:center;margin-bottom:12px}.heading h1{font-size:30px;margin-top:2px}.content{padding:18px 24px;min-height:0}.swatches{flex-wrap:wrap;align-items:center}.customColor{display:inline-flex;gap:6px;align-items:center;cursor:pointer}.customColor input{width:29px;height:29px;padding:0;border:0;background:transparent;cursor:pointer}.customColor code,.cost{font-weight:500}.cost{display:block;margin-top:4px;padding-left:21px}.builder main{margin-block:0}
.top img,.storeHead img,.upload img{height:38px;width:auto;max-width:min(190px,40vw);object-fit:contain;flex-shrink:0}
@media(max-width:640px){.builder footer{padding-right:78px}}
</style>
