<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { errorText } from '@/api'
import { useBrief, useBriefList, useOverview } from '@/queries'
import BriefLibrary from '@/components/BriefLibrary.vue'
import LibraryDialogs from '@/components/LibraryDialogs.vue'
import { useLibrary } from '@/library'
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
const brief = useBrief(openId)
const briefs = useBriefList()
const { briefMenu, share } = useLibrary()
// The open brief as the menu needs it (its folder from the list; outside any until the list is in).
const openEntry = computed(() => briefs.data.value?.find((b) => b.id === openId.value)
  ?? { id: openId.value, text: brief.data.value?.brief.text ?? '', folder_id: 0 })


const nav = computed<NavigationMenuItem[]>(() => [
  { label: 'New brief', icon: 'i-lucide-circle-plus', to: '/', active: openId.value === 0 },
])

</script>

<template>
  <UApp>
    <UDashboardGroup unit="rem">
      <UDashboardSidebar collapsible resizable :min-size="15" :default-size="20" :max-size="30" class="py-4">
        <template #header="{ collapsed }">
          <div v-if="!collapsed" class="flex flex-col">
            <span class="font-semibold text-highlighted">Smart Campaign Composer</span>
            <span class="text-xs text-muted">{{ overview.data.value?.tenant.name ?? '…' }}</span>
          </div>
          <UDashboardSidebarCollapse class="ms-auto" />
        </template>

        <template #default="{ collapsed }">
          <UNavigationMenu :items="nav" :collapsed="collapsed" orientation="vertical" />
          <BriefLibrary v-if="!collapsed" :open-id="openId" />
        </template>
      </UDashboardSidebar>

      <UDashboardPanel id="main">
        <template #header>
          <!-- The open brief by its id, top left; its actions top right (share, move, delete). -->
          <UDashboardNavbar :title="openId ? `Brief #${openId}` : 'New brief'" :toggle="{ class: 'lg:hidden' }">
            <template v-if="openId" #right>
              <UTooltip text="Copy the link to this brief">
                <UButton icon="i-lucide-share" variant="ghost" color="neutral" aria-label="Share" @click="share(openId)" />
              </UTooltip>
              <UDropdownMenu :items="briefMenu(openEntry)">
                <UButton icon="i-lucide-ellipsis" variant="ghost" color="neutral" aria-label="Brief actions" />
              </UDropdownMenu>
            </template>
          </UDashboardNavbar>
        </template>

        <template #body>
          <UContainer class="max-w-4xl flex flex-col gap-6 px-0 sm:px-0 lg:px-0">
            <UAlert v-if="overview.isError.value" color="error" variant="subtle" :title="errorText(overview.error.value)" />

            <Transition name="fade" mode="out-in">
              <NewBrief v-if="openId === 0" :overview="overview.data.value" />
              <UAlert v-else-if="brief.isError.value" color="error" variant="subtle" :title="errorText(brief.error.value)">
                <template #actions><UButton size="sm" variant="outline" label="New brief" to="/" /></template>
              </UAlert>
              <div v-else-if="!brief.data.value || !page" class="flex flex-col gap-4">
                <USkeleton class="h-14 w-full" /><USkeleton class="h-28 w-full" /><USkeleton class="h-48 w-full" />
              </div>
              <Transition v-else :name="slide" mode="out-in">
                <component :is="views[page]" :key="`${page}${openId}`" :view="brief.data.value" />
              </Transition>
            </Transition>
          </UContainer>
        </template>
      </UDashboardPanel>
      <LibraryDialogs :open-id="openId" />
    </UDashboardGroup>
  </UApp>
</template>
