<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { api, errorText, type Brief, type BriefView as View, type Load, type Overview } from './api'
import NewBrief from './components/NewBrief.vue'
import BriefView from './components/BriefView.vue'

const route = useRoute()
const router = useRouter()

const overview = ref<Load<Overview>>({ kind: 'loading' })
const briefs = ref<Brief[]>([])
const current = ref<Load<View>>({ kind: 'loading' })

// The open brief comes from the URL; 0 means the "new brief" screen.
const openId = computed<number>(() => (route.name === 'brief' ? Number(route.params.id) : 0))

onMounted(async () => {
  try {
    const [o, list] = await Promise.all([api.overview(), api.briefs()])
    overview.value = { kind: 'ready', value: o }
    briefs.value = list
  } catch (e) {
    overview.value = { kind: 'failed', error: errorText(e) }
  }
})

// Load the brief the URL names; a slower earlier request never overwrites a newer one.
let request = 0
watch(openId, async (id) => {
  if (id === 0) return
  refreshList()
  if (current.value.kind === 'ready' && current.value.value.brief.id === id) return // already shown
  const mine = ++request
  current.value = { kind: 'loading' }
  try {
    const v = await api.brief(id)
    if (mine === request) current.value = { kind: 'ready', value: v }
  } catch (e) {
    if (mine === request) current.value = { kind: 'failed', error: errorText(e) }
  }
}, { immediate: true })

// The sidebar list, refreshed when the open brief changes (a brief created while the user
// navigated away still appears).
async function refreshList(): Promise<void> {
  try {
    briefs.value = await api.briefs()
  } catch {
    // the list is a convenience; the open brief shows its own errors
  }
}

// A brief was created or changed: show it, keep the sidebar in step.
function show(v: View): void {
  current.value = { kind: 'ready', value: v }
  const i = briefs.value.findIndex((b) => b.id === v.brief.id)
  if (i === -1) briefs.value = [v.brief, ...briefs.value]
  else briefs.value[i] = v.brief
  if (openId.value !== v.brief.id) router.push({ name: 'brief', params: { id: v.brief.id } })
}

const short = (text: string): string => (text.length > 44 ? text.slice(0, 44) + '…' : text)
const icon = { draft: 'i-lucide-file', clarifying: 'i-lucide-circle-help', audience_ready: 'i-lucide-users', rejected: 'i-lucide-ban' } as const

const nav = computed<NavigationMenuItem[]>(() => [
  { label: 'New brief', icon: 'i-lucide-circle-plus', to: '/', active: openId.value === 0 },
])

const history = computed<NavigationMenuItem[]>(() => [
  { label: 'Briefs', type: 'label' },
  ...briefs.value.map((b) => ({
    label: short(b.text),
    icon: icon[b.status],
    to: `/briefs/${b.id}`,
    active: b.id === openId.value,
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
            <span class="text-xs text-muted">{{ overview.kind === 'ready' ? overview.value.tenant.name : '…' }}</span>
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
        <UContainer class="max-w-4xl py-6 lg:py-10 flex flex-col gap-6">
          <div class="flex items-center gap-2 lg:hidden"><!-- phones: the sidebar opens from here -->
            <UDashboardSidebarToggle />
            <span class="font-semibold text-highlighted">Smart Campaign Composer</span>
          </div>
          <UAlert v-if="overview.kind === 'failed'" color="error" variant="subtle" :title="overview.error" />

          <NewBrief v-if="openId === 0" :overview="overview" @created="show" />
          <template v-else>
            <p v-if="current.kind === 'loading'" class="text-sm text-muted">Loading…</p>
            <UAlert v-else-if="current.kind === 'failed'" color="error" variant="subtle" :title="current.error">
              <template #actions><UButton size="sm" variant="outline" label="New brief" to="/" /></template>
            </UAlert>
            <BriefView v-else :key="current.value.brief.id" :view="current.value" @updated="show" />
          </template>
        </UContainer>
      </div>
    </UDashboardGroup>
  </UApp>
</template>
