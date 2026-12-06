<script setup lang="ts">
// Live sending: per channel, how many are sent, failed, skipped and still pending, polled every
// second while the campaign sends; pause, resume and stop (each once at a time).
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
watch(() => p.value?.status, () => qc.invalidateQueries({ queryKey: keys.campaign(props.briefId) }))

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
  onSuccess: (v) => qc.setQueryData(['progress', props.campaignId], v),
})
const confirmStop = ref(false)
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

type Part = { key: keyof ChannelCounts; label: string; cls: string }
const parts: Part[] = [
  { key: 'sent', label: 'sent', cls: 'bg-success' },
  { key: 'failed', label: 'failed', cls: 'bg-error' },
  { key: 'skipped_no_consent', label: 'no consent', cls: 'bg-warning' },
  { key: 'skipped_invalid_address', label: 'bad address', cls: 'bg-warning/60' },
  { key: 'cancelled', label: 'cancelled', cls: 'bg-accented' },
]
const total = (c: ChannelCounts) => parts.reduce((n, x) => n + c[x.key], 0) + c.pending
const pct = (n: number, of: number) => (of ? `${(n / of) * 100}%` : '0%')
const channels = computed(() => (p.value ? ([['SMS', p.value.sms], ['Email', p.value.email]] as const).filter(([, c]) => total(c) > 0) : []))
const color = { approved: 'neutral', sending: 'primary', paused: 'warning', completed: 'success', stopped: 'error', draft: 'neutral' } as const
</script>

<template>
  <UCard v-if="p">
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="font-semibold">Sending</span>
        <div class="flex items-center gap-2">
          <span v-if="p.status === 'sending'" class="text-xs text-muted tabular-nums">{{ rate }}/s</span>
          <UBadge :label="p.status" :color="color[p.status]" variant="subtle" />
        </div>
      </div>
    </template>

    <div class="flex flex-col gap-4">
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
        </div>
      </div>

      <UAlert v-if="control.isError.value" color="error" variant="subtle" :title="errorText(control.error.value)" />
      <div v-if="live(p.status)" class="flex gap-2">
        <UButton v-if="p.status === 'paused'" label="Resume" icon="i-lucide-play" :loading="control.isPending.value"
          :disabled="control.isPending.value" @click="act(() => api.resume(campaignId))" />
        <UButton v-else label="Pause" icon="i-lucide-pause" variant="outline" :loading="control.isPending.value"
          :disabled="control.isPending.value" @click="act(() => api.pause(campaignId))" />
        <UButton :label="confirmStop ? 'Confirm stop' : 'Stop'" color="error" variant="ghost" :disabled="control.isPending.value"
          @click="stop" />
      </div>
    </div>
  </UCard>
  <UCard v-if="p">
    <template #header><span class="font-semibold">Deliveries</span></template>
    <DeliveryList :campaign-id="campaignId" :live="live(p.status)" />
  </UCard>
</template>
