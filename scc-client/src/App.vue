<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import tenantLogo from '@/assets/tenant-logo.png'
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
import { pages, useFlowSteps, type Page } from '@/steps'
import Steps from '@/components/Steps.vue'

const route = useRoute()

// The open brief comes from the URL; 0 means the "new brief" screen.
const page = computed<Page | undefined>(() => pages.find((p) => p === route.name))
// The open brief: its public id from the URL ("" on the new-brief screen), its internal id once read.
const openUid = computed<string>(() => (page.value ? String(route.params['uid']) : ''))
const views = { brief: BriefView, message: MessageView, approve: ApproveView, sending: SendingView } as const

// A page further along the flow slides in from the right; going back, from the left.
const slide = ref<'slide-left' | 'slide-right'>('slide-left')
watch(page, (to, from) => {
  if (to && from) slide.value = pages.indexOf(to) >= pages.indexOf(from) ? 'slide-left' : 'slide-right'
})

const overview = useOverview()
const brief = useBrief(openUid)
const openId = computed<number>(() => (openUid.value ? (brief.data.value?.brief.id ?? 0) : 0))
const { steps, step } = useFlowSteps(computed(() => (openUid.value ? brief.data.value : undefined)))
const briefs = useBriefList()
const { briefMenu, share } = useLibrary()
// The open brief as the menu needs it (its folder from the list; outside any until the list is in).
const openEntry = computed(() => briefs.data.value?.find((b) => b.uid === openUid.value)
  ?? { id: openId.value, uid: openUid.value, text: brief.data.value?.brief.text ?? '', folder_id: 0 })

// The brief's id on the bar: a click copies it.
const toast = useToast()
async function copyId(): Promise<void> {
  await navigator.clipboard.writeText(openUid.value)
  toast.add({ title: 'Brief id copied', description: openUid.value, icon: 'i-lucide-copy', color: 'success' })
}


const nav = computed<NavigationMenuItem[]>(() => [
  { label: 'New brief', icon: 'i-lucide-circle-plus', to: '/', active: openUid.value === '' },
])

</script>

<template>
  <UApp>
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
          <UNavigationMenu :items="nav" :collapsed="collapsed" orientation="vertical" />
          <BriefLibrary v-if="!collapsed" :open-id="openId" />
        </template>
      </UDashboardSidebar>

      <UDashboardPanel id="main">
        <template #header>
          <!-- The open brief by its id, top left; its actions top right (share, move, delete). -->
          <UDashboardNavbar :toggle="{ class: 'lg:hidden' }" :ui="{ root: 'h-auto min-h-(--ui-header-height) py-2 gap-4', center: 'hidden md:flex flex-1 min-w-0 justify-center', left: 'shrink-0', right: 'shrink-0' }">
            <template #title>
              <UTooltip v-if="openUid" text="Copy the brief id">
                <button type="button" class="flex items-center gap-1.5 font-mono text-sm text-highlighted hover:text-primary transition-colors"
                  @click="copyId">
                  {{ openUid }} <UIcon name="i-lucide-copy" class="size-3.5 text-muted" />
                </button>
              </UTooltip>
              <span v-else class="font-semibold text-highlighted">New brief</span>
            </template>
            <template #default>
              <div class="w-full max-w-3xl">
                <Steps :steps="steps" :current="step" :brief-uid="openUid" />
              </div>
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
          <UContainer class="max-w-4xl flex flex-col gap-6 px-0 sm:px-0 lg:px-0">
            <UAlert v-if="overview.isError.value" color="error" variant="subtle" :title="errorText(overview.error.value)" />

            <Transition name="fade" mode="out-in">
              <NewBrief v-if="openUid === ''" :overview="overview.data.value" />
              <UAlert v-else-if="brief.isError.value" color="error" variant="subtle" :title="errorText(brief.error.value)">
                <template #actions><UButton size="sm" variant="outline" label="New brief" to="/" /></template>
              </UAlert>
              <div v-else-if="!brief.data.value || !page" class="flex flex-col gap-4">
                <USkeleton class="h-14 w-full" /><USkeleton class="h-28 w-full" /><USkeleton class="h-48 w-full" />
              </div>
              <Transition v-else :name="slide" mode="out-in">
                <component :is="views[page]" :key="`${page}${openUid}`" :view="brief.data.value" />
              </Transition>
            </Transition>
          </UContainer>
        </template>
      </UDashboardPanel>
      <LibraryDialogs :open-id="openId" />
    </UDashboardGroup>
  </UApp>
</template>
