<script setup lang="ts">
import { campaignTone, deliveryLabel, deliveryTone, toneBg } from '@/theme'
// Live sending: per channel, how many are sent, failed, skipped and still pending, polled every
// second while the campaign sends; start (after approval), pause, resume and stop (each once at a time).
import { computed, ref, watch } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { api, errorText, fmt, type ChannelCounts, type Progress } from '@/api'
import { keys } from '@/queries'
import DeliveryList from '@/components/DeliveryList.vue'

const props = defineProps<{ campaignId: number; briefId: number }>()
const qc = useQueryClient()

const live = (s: Progress['status'] | undefined) => s === 'approved' || s === 'sending' || s === 'paused'
const progress = useQuery({
  queryKey: computed(() => ['progress', props.campaignId]),
  queryFn: () => api.progress(props.campaignId),
  refetchInterval: (q) => (live(q.state.data?.status) ? 1000 : false),
})
const p = computed(() => progress.data.value)

// The campaign's status changes here: keep the rest of the page (steps, badges) in step.
watch(() => p.value?.status, () => {
  qc.invalidateQueries({ queryKey: keys.campaign(props.briefId) })
  qc.invalidateQueries({ queryKey: ['deliveries', props.campaignId] }) // the last rows, now final
})

// The provider said a channel is saturated: nothing new goes to it until then (1, 5, 10 minutes;
// still saturated after the last wait, sending pauses by itself, D44). Shown on the channel's row.
function holdOf(name: string): string {
  const h = p.value?.holds.find((x) => x.channel === name.toLowerCase())
  if (!h) return ''
  const time = new Date(h.until).toLocaleTimeString()
  return `the provider is saturated: nothing new is sent until ${time} (wait ${h.wait} of ${h.of}; after the last, sending pauses)`
}

// A campaign that ended with failures does not look like a clean one.
const failed = computed(() => (p.value ? p.value.sms.failed + p.value.email.failed : 0))
const statusLabel = computed(() => (p.value?.status === 'completed' && failed.value ? `completed · ${fmt(failed.value)} failed` : p.value?.status ?? ''))

// Sends per second, from the last two polls.
const rate = ref(0)
let last = { at: 0, sent: 0 }
watch(p, (v) => {
  if (!v) return
  const sent = v.sms.sent + v.email.sent
  const now = Date.now()
  if (last.at) rate.value = Math.max(0, Math.round(((sent - last.sent) * 1000) / (now - last.at)))
  last = { at: now, sent }
})

const control = useMutation({
  mutationFn: (f: () => Promise<Progress>) => f(),
  onSuccess: (v) => {
    qc.setQueryData(['progress', props.campaignId], v)
    qc.invalidateQueries({ queryKey: ['deliveries', props.campaignId] }) // the rows changed (start, stop)
  },
})
const confirmStop = ref(false)
// Scheduled sending: a local date and time (the browser's zone), sent as an instant.
const when = ref('')
function schedule(): void {
  if (when.value) act(() => api.schedule(props.campaignId, new Date(when.value).toISOString()))
}
const startsAt = computed(() => (p.value?.starts_at ? new Date(p.value.starts_at).toLocaleString() : ''))
function act(f: () => Promise<Progress>): void {
  if (!control.isPending.value) control.mutate(f)
}
function stop(): void {
  if (!confirmStop.value) {
    confirmStop.value = true
    setTimeout(() => (confirmStop.value = false), 4000)
    return
  }
  confirmStop.value = false
  act(() => api.stop(props.campaignId))
}

type Part = { key: Exclude<keyof ChannelCounts, 'pending'>; label: string; cls: string }
const parts: Part[] = (['sent', 'failed', 'skipped_no_consent', 'skipped_invalid_address', 'skipped_duplicate', 'cancelled'] as const)
  .map((key) => ({ key, label: deliveryLabel[key], cls: toneBg[deliveryTone[key]] }))
const total = (c: ChannelCounts) => parts.reduce((n, x) => n + c[x.key], 0) + c.pending
const pct = (n: number, of: number) => (of ? `${(n / of) * 100}%` : '0%')
const channels = computed(() => (p.value ? ([['SMS', p.value.sms], ['Email', p.value.email]] as const).filter(([, c]) => total(c) > 0) : []))
</script>

<template>
  <UAlert v-if="progress.isError.value && !p" color="error" variant="subtle" icon="i-lucide-circle-alert"
    title="The sending status cannot be read right now" :description="errorText(progress.error.value)" />
  <UCard v-if="p" :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="font-semibold">Sending</span>
        <div class="flex items-center gap-2">
          <span v-if="p.status === 'sending'" class="text-xs text-muted tabular-nums">{{ rate }}/s</span>
          <UBadge :label="statusLabel" :color="failed && p.status === 'completed' ? 'warning' : campaignTone[p.status]" variant="subtle" />
        </div>
      </div>
    </template>

    <div class="flex flex-col gap-4">
      <UAlert v-if="p.status === 'paused' && p.paused_because" color="warning" variant="subtle" icon="i-lucide-pause-circle"
        title="Sending paused by itself" :description="p.paused_because" />
      <div v-for="[name, c] in channels" :key="name" class="flex flex-col gap-1.5">
        <div class="flex justify-between text-sm">
          <span class="font-medium">{{ name }}</span>
          <span class="tabular-nums text-muted">{{ fmt(total(c) - c.pending) }} / {{ fmt(total(c)) }}</span>
        </div>
        <div class="flex h-2.5 rounded-full overflow-hidden bg-elevated">
          <div v-for="x in parts" :key="x.key" :class="x.cls" class="h-full transition-[width] duration-700"
            :style="{ width: pct(c[x.key], total(c)) }" />
        </div>
        <div class="flex flex-wrap gap-x-3 text-xs text-muted tabular-nums">
          <span v-for="x in parts.filter((x) => c[x.key] > 0)" :key="x.key">{{ x.label }} {{ fmt(c[x.key]) }}</span>
          <span v-if="c.pending">pending {{ fmt(c.pending) }}</span>
          <span v-if="holdOf(name)" class="text-warning">{{ holdOf(name) }}</span>
        </div>
      </div>

      <UAlert v-if="control.isError.value" color="error" variant="subtle" :title="errorText(control.error.value)" />
      <!-- Approved: frozen and waiting for the marketer to start it. -->
      <div v-if="p.status === 'approved'" class="flex flex-wrap items-center gap-3">
        <UButton :label="startsAt ? 'Start now' : 'Start sending'" icon="i-lucide-send" color="primary" variant="solid" :loading="control.isPending.value"
          :disabled="control.isPending.value" @click="act(() => api.start(campaignId))" />
        <template v-if="startsAt">
          <span class="text-sm">Starts by itself at <span class="font-medium">{{ startsAt }}</span></span>
          <UButton label="Cancel schedule" variant="ghost" color="neutral" :disabled="control.isPending.value"
            @click="act(() => api.unschedule(campaignId))" />
        </template>
        <template v-else>
          <UInput v-model="when" type="datetime-local" size="sm" aria-label="Start at" />
          <UButton label="Schedule" icon="i-lucide-calendar-clock" variant="soft" :disabled="!when || control.isPending.value" @click="schedule" />
        </template>
        <span class="w-full text-xs text-muted">The message and the recipients are frozen; nothing has gone out yet.</span>
      </div>
      <div v-else-if="live(p.status)" class="flex gap-2">
        <UButton v-if="p.status === 'paused'" label="Resume" icon="i-lucide-play" :loading="control.isPending.value"
          :disabled="control.isPending.value" @click="act(() => api.resume(campaignId))" />
        <UButton v-else label="Pause" icon="i-lucide-pause" :loading="control.isPending.value"
          :disabled="control.isPending.value" @click="act(() => api.pause(campaignId))" />
        <UButton :label="confirmStop ? 'Confirm stop' : 'Stop'" color="error" variant="ghost" :disabled="control.isPending.value"
          @click="stop" />
      </div>
    </div>
  </UCard>
  <UCard v-if="p" :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
    <template #header><span class="font-semibold">Deliveries</span></template>
    <DeliveryList :campaign-id="campaignId" :live="live(p.status)" />
  </UCard>
</template>
