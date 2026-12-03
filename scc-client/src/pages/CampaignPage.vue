<script setup lang="ts">
import { ref, watch } from 'vue'
import { api, type Campaign } from '../api'

const props = defineProps<{ id: number }>()
const campaign = ref<Campaign | null>(null)
const error = ref<string | null>(null)

watch(
  () => props.id,
  async (id) => {
    campaign.value = null
    error.value = null
    try {
      campaign.value = await api.campaign(id)
    } catch {
      error.value = 'Campaign not found'
    }
  },
  { immediate: true },
)

const when = (iso: string) => new Date(iso).toLocaleString('en-GB', { timeZone: 'Europe/Istanbul', timeZoneName: 'short' })
</script>

<template>
  <UDashboardPanel :id="`campaign-${id}`" class="min-h-0">
    <template #header>
      <UDashboardNavbar :title="`Campaign #${id}`">
        <template #leading><UDashboardSidebarCollapse /></template>
      </UDashboardNavbar>
    </template>
    <template #body>
      <UContainer class="max-w-3xl py-6 flex flex-col gap-4">
        <UAlert v-if="error" color="error" variant="subtle" :title="error" />
        <template v-if="campaign">
          <UPageCard title="Brief" :description="`${campaign.created_by} · ${when(campaign.created_at)}`">
            <p class="whitespace-pre-wrap text-highlighted">{{ campaign.brief }}</p>
          </UPageCard>
          <UPageCard title="Audience" icon="i-lucide-users" description="Segment rule and audience size come in the next step.">
          </UPageCard>
        </template>
      </UContainer>
    </template>
  </UDashboardPanel>
</template>
