import './assets/css/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from '@/App.vue'
import router from '@/router'
import ui from '@nuxt/ui/vue-plugin'
import { initServiceWorker } from '../plugins/sw.client'

initServiceWorker()

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ui)
app.mount('#app')
