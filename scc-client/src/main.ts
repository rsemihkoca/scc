import './assets/main.css'

import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ui from '@nuxt/ui/vue-plugin'
import { VueQueryPlugin } from '@tanstack/vue-query'
import App from '@/App.vue'

// Two screens: a new brief (/) and one brief (/briefs/:id). App.vue reads the route; the URL is
// the single source of what is open, so a refresh keeps it.
const empty = { render: () => null }
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'new', component: empty },
    { path: '/briefs/:id(\\d+)', name: 'brief', component: empty },
    { path: '/:rest(.*)*', redirect: '/' },
  ],
})

createApp(App).use(router).use(ui).use(VueQueryPlugin).mount('#app')
