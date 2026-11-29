<script setup lang="ts">
import {ref,watch,onUnmounted} from 'vue'
import StoreBuilder from '../../src/components/reseller/StoreBuilder.vue'
import {setI18nLocale} from '../../src/i18n'
const lang=ref<'zh-CN'|'zh-TW'|'en-US'>('zh-CN')
watch(lang,value=>void setI18nLocale(value))
const busy=ref(false),note=ref('')
const domain='shop.example.com'
const supplyPrices: Record<string,number> = {'GPT Plus':110,'GPT Pro 100':619,'GPT Pro 200':1000}
const key='xgai-local-builder-v2'
const initial=()=>({step:0,name:'Nova AI',color:'#7946c7',logo:'',favicon:'',products:[{title:'GPT Plus',price:119,listed:true},{title:'GPT Pro 100',price:662,listed:true},{title:'GPT Pro 200',price:1061,listed:false}].map(p=>({...p,key:p.title,cost:String(supplyPrices[p.title])})),verified:false})
function restore(){try{return JSON.parse(localStorage.getItem(key)||'null')||initial()}catch{return initial()}}
const state=ref<ReturnType<typeof initial>>(restore())
const records=[{type:'A',host:'shop',value:'192.0.2.1'},{type:'TXT',host:'_xuegao-verify.shop',value:'demo-domain-verification'}]
watch(state,s=>{try{localStorage.setItem(key,JSON.stringify(s))}catch{}},{deep:true})

let timer:ReturnType<typeof setTimeout>
function verify(){busy.value=true;timer=setTimeout(()=>{state.value.verified=true;busy.value=false},850)}
onUnmounted(()=>clearTimeout(timer))
function upload(file:File,field:'logo'|'favicon'){const reader=new FileReader();reader.onload=()=>{state.value[field]=String(reader.result)};reader.readAsDataURL(file)}
</script>
<template><StoreBuilder v-model="state" v-model:lang="lang" v-model:note="note" demo :domain="domain" :records="records" :busy="busy" @advance="state.step++" @verify="verify" @upload="upload" @reset="state=initial();note=''" /></template>
