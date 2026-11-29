import { createHead } from '@unhead/vue/client'
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import i18n from '../../src/i18n'
import '../../src/style.css'
import '../../src/templates/xgai/styles/xgai.css'
import Builder from './Builder.vue'

createApp(Builder).use(createHead()).use(createPinia()).use(i18n).mount('#app')
