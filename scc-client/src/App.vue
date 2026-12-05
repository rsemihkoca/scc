<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { NavigationMenuItem } from '@nuxt/ui'
import { api, type Brief, type BriefView as View, type Overview } from './api'
import NewBrief from './components/NewBrief.vue'
import BriefView from './components/BriefView.vue'

const overview = ref<Overview | null>(null)
const briefs = ref<Brief[]>([])
const current = ref<View | null>(null) // null: the "new brief" screen
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    ;[overview.value, briefs.value] = await Promise.all([api.overview(), api.briefs()])
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})

async function open(id: number): Promise<void> {
  try {
    current.value = await api.brief(id)
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
}

// Keep the sidebar in step with the brief shown.
function show(v: View): void {
  current.value = v
  const i = briefs.value.findIndex((b) => b.id === v.brief.id)
  if (i === -1) briefs.value = [v.brief, ...briefs.value]
  else briefs.value[i] = v.brief
}

const short = (text: string): string => (text.length > 44 ? text.slice(0, 44) + '…' : text)
const icon = { draft: 'i-lucide-file', clarifying: 'i-lucide-circle-help', audience_ready: 'i-lucide-users', rejected: 'i-lucide-ban' } as const

const nav = computed<NavigationMenuItem[]>(() => [
  { label: 'New brief', icon: 'i-lucide-circle-plus', active: current.value === null, onSelect: () => (current.value = null) },
])

const history = computed<NavigationMenuItem[]>(() => [
  { label: 'Briefs', type: 'label' },
  ...briefs.value.map((b) => ({
    label: short(b.text),
    icon: icon[b.status],
    active: b.id === current.value?.brief.id,
    onSelect: () => open(b.id),
  })),
])
</script>

<template>
  <UApp>
    <UDashboardGroup unit="rem">
      <UDashboardSidebar collapsible resizable :min-size="14" class="py-4">
        <template #header="{ collapsed }">
          <div v-if="!collapsed" class="flex flex-col">
            <span class="font-semibold text-highlighted">Smart Campaign Composer</span>
            <span class="text-xs text-muted">{{ overview?.tenant.name ?? '…' }}</span>
          </div>
          <UDashboardSidebarCollapse class="ms-auto" />
        </template>

        <template #default="{ collapsed }">
          <UNavigationMenu :items="nav" :collapsed="collapsed" orientation="vertical" />
          <UNavigationMenu v-if="!collapsed" :items="history" orientation="vertical" />
          <p v-if="!collapsed && !briefs.length" class="px-2.5 text-sm text-muted">No briefs yet.</p>
        </template>
      </UDashboardSidebar>

      <div class="flex-1 flex m-0 lg:m-4 lg:ml-0 rounded-lg lg:ring ring-default bg-default min-w-0 overflow-y-auto">
        <UContainer class="max-w-4xl py-10 flex flex-col gap-6">
          <UAlert v-if="error" color="error" variant="subtle" :title="error" />
          <BriefView v-if="current" :key="current.brief.id" :view="current" @updated="show" />
          <NewBrief v-else :overview="overview" @created="show" />
        </UContainer>
      </div>
    </UDashboardGroup>
  </UApp>
</template>
