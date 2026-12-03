<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { NavigationMenuItem } from '@nuxt/ui'
import { api, type Brief, type Overview } from './api'
import NewBrief from './components/NewBrief.vue'
import BriefView from './components/BriefView.vue'

const overview = ref<Overview | null>(null)
const briefs = ref<Brief[]>([])
const selectedId = ref<number | null>(null) // null: the "new brief" screen
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    ;[overview.value, briefs.value] = await Promise.all([api.overview(), api.briefs()])
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})

const selected = computed<Brief | null>(() => briefs.value.find((b) => b.id === selectedId.value) ?? null)

const short = (text: string): string => (text.length > 44 ? text.slice(0, 44) + '…' : text)

const nav = computed<NavigationMenuItem[]>(() => [
  {
    label: 'New brief',
    icon: 'i-lucide-circle-plus',
    active: selectedId.value === null,
    onSelect: () => (selectedId.value = null),
  },
])

const history = computed<NavigationMenuItem[]>(() => [
  { label: 'Briefs', type: 'label' },
  ...briefs.value.map((b) => ({
    label: short(b.text),
    active: b.id === selectedId.value,
    onSelect: () => (selectedId.value = b.id),
  })),
])

function onCreated(b: Brief): void {
  briefs.value = [b, ...briefs.value]
  selectedId.value = b.id
}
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

      <div class="flex-1 flex m-0 lg:m-4 lg:ml-0 rounded-lg lg:ring ring-default bg-default min-w-0 overflow-hidden">
        <UContainer class="max-w-3xl py-10 flex flex-col gap-6">
          <UAlert v-if="error" color="error" variant="subtle" :title="error" />
          <BriefView v-if="selected" :brief="selected" />
          <NewBrief v-else :overview="overview" @created="onCreated" />
        </UContainer>
      </div>
    </UDashboardGroup>
  </UApp>
</template>
