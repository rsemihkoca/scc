import { createRouter, createWebHistory } from 'vue-router'
import { api, me } from './api'
import LoginPage from './pages/LoginPage.vue'
import AppLayout from './layouts/AppLayout.vue'
import NewCampaign from './pages/NewCampaign.vue'
import CampaignPage from './pages/CampaignPage.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: LoginPage, meta: { public: true } },
    {
      path: '/',
      component: AppLayout,
      children: [
        { path: '', component: NewCampaign },
        { path: 'c/:id', component: CampaignPage, props: (r) => ({ id: Number(r.params.id) }) },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  if (!me.value) {
    me.value = await api.me().catch(() => null)
  }
  if (!to.meta.public && !me.value) return { path: '/login', query: { next: to.fullPath } }
  if (to.path === '/login' && me.value) return { path: '/' }
})
