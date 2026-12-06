import './assets/main.css'

import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ui from '@nuxt/ui/vue-plugin'
import { VueQueryPlugin } from '@tanstack/vue-query'
import App from '@/App.vue'

// Screens: a new brief (/), then one page per part of a brief's flow (steps.ts: pages). App.vue reads the route; the URL is
// the single source of what is open, so a refresh keeps it.
const empty = { render: () => null }
export const router = createRouter({
  history: createWebHistory(),
  // A step link (#step-audience) scrolls the page's own scroller to that section.
  scrollBehavior: (to) => {
    if (to.hash) setTimeout(() => document.querySelector(to.hash)?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 350)
    return false
  },
  routes: [
    { path: '/', name: 'new', component: empty },
    { path: '/briefs/:uid([0-9a-f-]{36})', name: 'brief', component: empty },
    { path: '/briefs/:uid([0-9a-f-]{36})/edit', name: 'edit', component: empty },
    { path: '/briefs/:uid([0-9a-f-]{36})/message', name: 'message', component: empty },
    { path: '/briefs/:uid([0-9a-f-]{36})/approve', name: 'approve', component: empty },
    { path: '/briefs/:uid([0-9a-f-]{36})/sending', name: 'sending', component: empty },
    { path: '/:rest(.*)*', redirect: '/' },
  ],
})

createApp(App).use(router).use(ui).use(VueQueryPlugin).mount('#app')
