<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import tenantLogo from '@/assets/tenant-logo.png'
import { useRoute } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { errorText } from '@/api'
import { keys, useBrief, useBriefList, useOverview } from '@/queries'
import { useQueryClient } from '@tanstack/vue-query'
import BriefLibrary from '@/components/BriefLibrary.vue'
import LibraryDialogs from '@/components/LibraryDialogs.vue'
import { useLibrary } from '@/library'
import { briefParts } from '@/brief'
import { useUnread } from '@/unread'
import NewBrief from '@/components/NewBrief.vue'
import BriefView from '@/components/BriefView.vue'
import MessageView from '@/components/MessageView.vue'
import EditView from '@/components/EditView.vue'
import ApproveView from '@/components/ApproveView.vue'
import SendingView from '@/components/SendingView.vue'
import { pages, useFlowSteps, type Page } from '@/steps'
import FlowNav from '@/components/FlowNav.vue'

const route = useRoute()

// The open brief comes from the URL; 0 means the "new brief" screen.
const page = computed<Page | undefined>(() => pages.find((p) => p === route.name))
// The open brief: its public id from the URL ("" on the new-brief screen), its internal id once read.
const openUid = computed<string>(() => (page.value ? String(route.params['uid']) : ''))
const views = { edit: EditView, brief: BriefView, message: MessageView, approve: ApproveView, sending: SendingView } as const

// A page further along the flow slides in from the right; going back, from the left.
const slide = ref<'slide-left' | 'slide-right'>('slide-left')
watch(page, (to, from) => {
  if (to && from) slide.value = pages.indexOf(to) >= pages.indexOf(from) ? 'slide-left' : 'slide-right'
})

const overview = useOverview()
const brief = useBrief(openUid)
// Placeholders only for a load that takes a while: a quick one would flash them for an instant.
const slow = ref(false)
let slowTimer: ReturnType<typeof setTimeout> | undefined
watch(() => !!openUid.value && !brief.data.value, (loading) => {
  clearTimeout(slowTimer)
  slow.value = false
  if (loading) slowTimer = setTimeout(() => (slow.value = true), 250)
}, { immediate: true })

// The brief on screen is read; one still planning is watched, so an answer that comes while the
// marketer is elsewhere shows as unread in the sidebar.
const { seen } = useUnread()
const qc = useQueryClient()
watch(() => [openUid.value, brief.data.value?.plan.outcome.status] as const, ([uid, status], before) => {
  if (uid) seen(uid, status === 'planning')
  else seen('', false)
  if (before && before[0] === uid && before[1] === 'planning' && status !== 'planning') qc.invalidateQueries({ queryKey: keys.briefs })
}, { immediate: true })

// The sidebar's search (briefs by the start of their id or by words).
const search = ref('')
const openSaid = computed(() => briefParts(brief.data.value?.brief.text ?? '').said)
const openId = computed<number>(() => (openUid.value ? (brief.data.value?.brief.id ?? 0) : 0))
const { steps, step } = useFlowSteps(computed(() => (openUid.value ? brief.data.value : undefined)))
// The step on screen: the page, and on the brief page how far its plan is.
const viewing = computed<number>(() => {
  const status = brief.data.value?.plan.outcome.status
  switch (page.value) {
    case 'edit': return 0
    case 'message': return 3
    case 'approve': return 4
    case 'sending': return 5
    case 'brief': return status === 'ready' ? 2 : status === 'clarify' ? 1 : 0
    default: return 0
  }
})
const briefs = useBriefList()
const { briefMenu, share } = useLibrary()
// The open brief as the menu needs it (its folder from the list; outside any until the list is in).
const openEntry = computed(() => briefs.data.value?.find((b) => b.uid === openUid.value)
  ?? { id: openId.value, uid: openUid.value, text: brief.data.value?.brief.text ?? '', folder_id: 0 })



const nav = computed<NavigationMenuItem[]>(() => [
  { label: 'New brief', icon: 'i-lucide-circle-plus', to: '/', active: openUid.value === '' },
])

</script>

<template>
  <UApp :toaster="{ position: 'top-center' }">
    <UDashboardGroup unit="rem">
      <UDashboardSidebar collapsible resizable :min-size="15" :default-size="20" :max-size="30" class="py-4">
        <template #header="{ collapsed }">
          <div v-if="!collapsed" class="flex flex-col gap-1.5">
            <!-- The customer (tenant) this workspace works for. -->
            <img :src="tenantLogo" :alt="overview.data.value?.tenant.name ?? 'Tenant'" class="h-4 w-auto self-start dark:invert" />
            <span class="text-xs text-muted">Smart Campaign Composer</span>
          </div>
          <UDashboardSidebarCollapse class="ms-auto" />
        </template>

        <template #default="{ collapsed }">
          <!-- The menu, top down: new, search, the open brief's flow, then the briefs by folder. -->
          <UNavigationMenu :items="nav" :collapsed="collapsed" orientation="vertical" />
          <UInput v-if="!collapsed" v-model="search" icon="i-lucide-search" placeholder="Search" size="md" variant="ghost"
            class="w-full" :ui="{ base: 'ps-9' }" />
          <Transition name="fade">
            <FlowNav v-if="!collapsed && openUid" :steps="steps" :current="step" :viewing="viewing" :brief-uid="openUid" class="mt-2" />
          </Transition>
          <BriefLibrary v-if="!collapsed" v-model:search="search" :open-id="openId" class="mt-2" />
        </template>
      </UDashboardSidebar>

      <UDashboardPanel id="main">
        <template #header>
          <!-- The open brief by its id, top left; its actions top right (share, move, delete). -->
          <UDashboardNavbar :toggle="{ class: 'lg:hidden' }" :ui="{ root: 'gap-4', center: 'hidden md:flex flex-1 min-w-0 justify-center', left: 'shrink-0', right: 'shrink-0' }">
            <template #title>
              <span v-if="!openUid" class="font-semibold text-highlighted">New brief</span>
              <span v-else class="truncate text-sm text-highlighted max-w-[60ch]" :title="openSaid">{{ openSaid }}</span>
            </template>
            <template v-if="openUid" #right>
              <UTooltip text="Copy the link to this brief">
                <UButton icon="i-lucide-share" variant="ghost" color="neutral" aria-label="Share" @click="share(openEntry)" />
              </UTooltip>
              <UDropdownMenu :items="briefMenu(openEntry)">
                <UButton icon="i-lucide-ellipsis" variant="ghost" color="neutral" aria-label="Brief actions" />
              </UDropdownMenu>
            </template>
          </UDashboardNavbar>
        </template>

        <template #body>
          <UContainer class="max-w-6xl flex flex-col gap-4 px-0 sm:px-0 lg:px-0">
            <UAlert v-if="overview.isError.value" color="error" variant="subtle" :title="errorText(overview.error.value)" />

            <!-- One transition for whatever is on screen, keyed by it: a refetch of the same page
                 changes nothing, a new page slides in once (no nested transitions, no flicker). -->
            <Transition :name="slide" mode="out-in">
              <NewBrief v-if="openUid === ''" key="new" :overview="overview.data.value" />
              <UAlert v-else-if="brief.isError.value" key="error" color="error" variant="subtle" :title="errorText(brief.error.value)">
                <template #actions><UButton size="sm" variant="outline" label="New brief" to="/" /></template>
              </UAlert>
              <div v-else-if="!brief.data.value || !page" key="loading" class="flex flex-col gap-4">
                <template v-if="slow"><USkeleton class="h-14 w-full" /><USkeleton class="h-28 w-full" /><USkeleton class="h-48 w-full" /></template>
              </div>
              <component :is="views[page]" v-else :key="`${page}${openUid}`" :view="brief.data.value" />
            </Transition>
          </UContainer>
        </template>
      </UDashboardPanel>
      <LibraryDialogs :open-id="openId" />
    </UDashboardGroup>
  </UApp>
</template>
