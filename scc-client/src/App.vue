<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { errorText } from '@/api'
import { useBrief, useBriefList, useOverview } from '@/queries'
import NewBrief from '@/components/NewBrief.vue'
import BriefView from '@/components/BriefView.vue'
import MessageView from '@/components/MessageView.vue'
import ApproveView from '@/components/ApproveView.vue'
import SendingView from '@/components/SendingView.vue'
import { pages, type Page } from '@/steps'

const route = useRoute()

// The open brief comes from the URL; 0 means the "new brief" screen.
const page = computed<Page | undefined>(() => pages.find((p) => p === route.name))
const openId = computed<number>(() => (page.value ? Number(route.params['id']) : 0))
const views = { brief: BriefView, message: MessageView, approve: ApproveView, sending: SendingView } as const

// A page further along the flow slides in from the right; going back, from the left.
const slide = ref<'slide-left' | 'slide-right'>('slide-left')
watch(page, (to, from) => {
  if (to && from) slide.value = pages.indexOf(to) >= pages.indexOf(from) ? 'slide-left' : 'slide-right'
})

const overview = useOverview()
const briefs = useBriefList()
const brief = useBrief(openId)

const short = (text: string): string => (text.length > 44 ? text.slice(0, 44) + '…' : text)
const icon = { draft: 'i-lucide-file', clarifying: 'i-lucide-circle-help', audience_ready: 'i-lucide-users', rejected: 'i-lucide-ban' } as const

const nav = computed<NavigationMenuItem[]>(() => [
  { label: 'New brief', icon: 'i-lucide-circle-plus', to: '/', active: openId.value === 0 },
])

const history = computed<NavigationMenuItem[]>(() => [
  { label: 'Briefs', type: 'label' },
  ...(briefs.data.value ?? []).map((b) => ({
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
            <span class="text-xs text-muted">{{ overview.data.value?.tenant.name ?? '…' }}</span>
          </div>
          <UDashboardSidebarCollapse class="ms-auto" />
        </template>

        <template #default="{ collapsed }">
          <UNavigationMenu :items="nav" :collapsed="collapsed" orientation="vertical" />
          <UNavigationMenu v-if="!collapsed" :items="history" orientation="vertical" />
          <p v-if="!collapsed && briefs.data.value?.length === 0" class="px-2.5 text-sm text-muted">No briefs yet.</p>
        </template>
      </UDashboardSidebar>

      <div class="flex-1 flex m-0 lg:m-4 lg:ml-0 rounded-lg lg:ring ring-default bg-default min-w-0 overflow-y-auto">
        <UContainer class="max-w-4xl py-6 lg:py-10 flex flex-col gap-6">
          <div class="flex items-center gap-2 lg:hidden"><!-- phones: the sidebar opens from here -->
            <UDashboardSidebarToggle />
            <span class="font-semibold text-highlighted">Smart Campaign Composer</span>
          </div>
          <UAlert v-if="overview.isError.value" color="error" variant="subtle" :title="errorText(overview.error.value)" />

          <NewBrief v-if="openId === 0" :overview="overview.data.value" />
          <template v-else>
            <UAlert v-if="brief.isError.value" color="error" variant="subtle" :title="errorText(brief.error.value)">
              <template #actions><UButton size="sm" variant="outline" label="New brief" to="/" /></template>
            </UAlert>
            <Transition v-else-if="brief.data.value && page" :name="slide" mode="out-in">
              <component :is="views[page]" :key="`${page}${openId}`" :view="brief.data.value" />
            </Transition>
            <p v-else class="text-sm text-muted">Loading…</p>
          </template>
        </UContainer>
      </div>
    </UDashboardGroup>
  </UApp>
</template>
