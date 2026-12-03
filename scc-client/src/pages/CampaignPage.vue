<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, ApiError, type CampaignView } from '../api'
import { describe } from '../rule'

const props = defineProps<{ id: number }>()
const campaign = ref<CampaignView | null>(null)
const error = ref<string | null>(null)
const retrying = ref(false)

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

async function retry() {
  retrying.value = true
  try {
    campaign.value = await api.resegment(props.id)
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : 'Could not re-plan, please try again'
  } finally {
    retrying.value = false
  }
}

const seg = computed(() => campaign.value?.segment ?? null)
const tz = computed(() => seg.value?.time_zone || 'Europe/Istanbul')
const when = (iso: string) => new Date(iso).toLocaleString('en-GB', { timeZone: tz.value, timeZoneName: 'short' })
const fmt = (n: number) => n.toLocaleString('en-US')
const wants = (ch: 'sms' | 'email') => !seg.value?.rule?.channels?.length || seg.value.rule.channels.includes(ch)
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

          <UPageCard title="Audience" icon="i-lucide-users">
            <template #description>
              <span v-if="seg">As of {{ when(seg.reference_at) }} · {{ seg.model }} · {{ (seg.duration_ms / 1000).toFixed(1) }}s</span>
              <span v-else>Not planned yet.</span>
            </template>
            <template #footer>
              <UButton :loading="retrying" icon="i-lucide-refresh-cw" color="neutral" variant="outline" size="sm" label="Re-plan from brief" @click="retry" />
            </template>

            <UAlert v-if="seg?.error" color="warning" variant="subtle" icon="i-lucide-triangle-alert" :title="seg.error" />

            <div v-if="seg?.counts" class="grid grid-cols-3 gap-3">
              <div class="rounded-lg border border-default p-3">
                <div class="text-xs text-muted">Matching customers</div>
                <div class="text-2xl font-bold text-highlighted">{{ fmt(seg.counts.total) }}</div>
              </div>
              <div class="rounded-lg border border-default p-3" :class="{ 'opacity-40': !wants('sms') }">
                <div class="text-xs text-muted">SMS (opted in)</div>
                <div class="text-2xl font-bold text-highlighted">{{ fmt(seg.counts.sms) }}</div>
              </div>
              <div class="rounded-lg border border-default p-3" :class="{ 'opacity-40': !wants('email') }">
                <div class="text-xs text-muted">Email (opted in)</div>
                <div class="text-2xl font-bold text-highlighted">{{ fmt(seg.counts.email) }}</div>
              </div>
            </div>

            <div v-if="seg?.rule" class="flex flex-col gap-1">
              <div class="text-sm font-medium text-highlighted">Rule</div>
              <p v-if="!seg.rule.conditions.length" class="text-sm text-muted">No filter: everyone.</p>
              <ul class="text-sm list-disc ps-5">
                <li v-for="(c, i) in seg.rule.conditions" :key="i">{{ describe(c, seg.reference_at, tz, 'TRY') }}</li>
              </ul>
              <p v-if="seg.rule.channels?.length" class="text-sm text-muted">Channels: {{ seg.rule.channels.join(', ') }}</p>
            </div>

            <template v-if="seg?.feedback">
              <div v-if="seg.feedback.mapped.length" class="flex flex-col gap-1">
                <div class="text-sm font-medium text-highlighted">Understood</div>
                <ul class="text-sm list-disc ps-5">
                  <li v-for="m in seg.feedback.mapped" :key="m.phrase"><b>“{{ m.phrase }}”</b> → {{ m.meaning }}</li>
                </ul>
              </div>
              <UAlert
                v-for="u in seg.feedback.unmapped" :key="u.phrase" color="warning" variant="subtle" icon="i-lucide-circle-help"
                :title="`Not applied: “${u.phrase}”`" :description="u.reason"
              />
              <div v-if="seg.feedback.assumptions.length" class="flex flex-col gap-1">
                <div class="text-sm font-medium text-highlighted">Assumptions</div>
                <ul class="text-sm list-disc ps-5">
                  <li v-for="a in seg.feedback.assumptions" :key="a">{{ a }}</li>
                </ul>
              </div>
              <div v-if="seg.feedback.content.length" class="flex flex-col gap-1">
                <div class="text-sm font-medium text-highlighted">For the message</div>
                <ul class="text-sm list-disc ps-5 text-muted">
                  <li v-for="c in seg.feedback.content" :key="c">{{ c }}</li>
                </ul>
              </div>
            </template>
          </UPageCard>
        </template>
      </UContainer>
    </template>
  </UDashboardPanel>
</template>
