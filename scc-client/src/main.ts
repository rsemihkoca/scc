import './assets/main.css'

import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ui from '@nuxt/ui/vue-plugin'
import App from './App.vue'

// Nuxt UI's dashboard components read the current route, so a router is required even with a
// single screen. App.vue decides what is shown.
const router = createRouter({ history: createWebHistory(), routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }] })

createApp(App).use(router).use(ui).mount('#app')
