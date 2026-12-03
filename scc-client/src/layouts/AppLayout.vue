<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { api, me, campaigns, refreshCampaigns, type Overview } from '../api'

const router = useRouter()
const overview = ref<Overview | null>(null)
const sidebarOpen = ref(false)

onMounted(async () => {
  const [ov] = await Promise.all([api.overview().catch(() => null), refreshCampaigns().catch(() => undefined)])
  overview.value = ov
})

const history = computed<NavigationMenuItem[]>(() => [
  { label: 'Geçmiş kampanyalar', type: 'label' },
  ...campaigns.value.map((c) => ({
    label: c.brief.length > 48 ? c.brief.slice(0, 48) + '…' : c.brief,
    to: `/c/${c.id}`,
  })),
])

async function logout() {
  await api.logout().catch(() => undefined)
  me.value = null
  campaigns.value = []
  await router.push('/login')
}
</script>

<template>
  <UDashboardGroup unit="rem">
    <UDashboardSidebar v-model:open="sidebarOpen" collapsible resizable :min-size="14" class="py-4">
      <template #header="{ collapsed }">
        <div v-if="!collapsed" class="flex flex-col">
          <span class="font-semibold text-highlighted">Smart Campaign Composer</span>
          <span class="text-xs text-muted">{{ overview?.brand.name ?? '…' }}</span>
        </div>
        <UDashboardSidebarCollapse class="ms-auto" />
      </template>

      <template #default="{ collapsed }">
        <UNavigationMenu
          :items="[{ label: 'Yeni kampanya', icon: 'i-lucide-circle-plus', to: '/' }]"
          :collapsed="collapsed"
          orientation="vertical"
        />
        <UNavigationMenu v-if="!collapsed" :items="history" orientation="vertical" />
        <p v-if="!collapsed && campaigns.length === 0" class="px-2.5 text-sm text-muted">Henüz kampanya yok.</p>
      </template>

      <template #footer="{ collapsed }">
        <UButton
          :label="collapsed ? undefined : `${me?.name} · Çıkış`"
          icon="i-lucide-log-out"
          color="neutral"
          variant="ghost"
          class="w-full"
          @click="logout"
        />
      </template>
    </UDashboardSidebar>

    <div class="flex-1 flex m-0 lg:m-4 lg:ml-0 rounded-lg lg:ring ring-default bg-default min-w-0 overflow-hidden">
      <RouterView :overview="overview" />
    </div>
  </UDashboardGroup>
</template>
