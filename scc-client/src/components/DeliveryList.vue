<script setup lang="ts">
// A campaign's deliveries, filtered by status and channel, newest first; open one to see every
// provider call it took. Refreshes while the campaign sends.
import { computed, reactive, ref, watch } from 'vue'
import { useInfiniteQuery, useQuery } from '@tanstack/vue-query'
import { api, fmt, type DeliveryFilter, type DeliveryRow } from '@/api'

const props = defineProps<{ campaignId: number; live: boolean }>()
const filter = reactive<DeliveryFilter>({ status: '', channel: '', person: '' })
// The person search waits for a pause in typing.
const person = ref('')
let typing: ReturnType<typeof setTimeout> | undefined
watch(person, (v) => { clearTimeout(typing); typing = setTimeout(() => (filter.person = v.trim()), 300) })

const list = useInfiniteQuery({
  queryKey: computed(() => ['deliveries', props.campaignId, filter.status, filter.channel, filter.person]),
  queryFn: ({ pageParam }) => api.deliveries(props.campaignId, filter, pageParam),
  initialPageParam: 0,
  getNextPageParam: (last) => (last.next > 0 ? last.next : undefined),
  refetchInterval: () => (props.live ? 2000 : false),
})
const rows = computed(() => list.data.value?.pages.flatMap((p) => p.rows) ?? [])

const open = ref(0)
const attempts = useQuery({
  queryKey: computed(() => ['attempts', open.value]),
  queryFn: () => api.attempts(open.value),
  enabled: computed(() => open.value > 0),
})

const statuses: { value: DeliveryFilter['status']; label: string }[] = [
  { value: '', label: 'All statuses' }, { value: 'pending', label: 'Pending' }, { value: 'sent', label: 'Sent' },
  { value: 'failed', label: 'Failed' }, { value: 'skipped_no_consent', label: 'No consent' },
  { value: 'skipped_invalid_address', label: 'Bad address' }, { value: 'cancelled', label: 'Cancelled' },
]
const channels: { value: DeliveryFilter['channel']; label: string }[] = [
  { value: '', label: 'All channels' }, { value: 'sms', label: 'SMS' }, { value: 'email', label: 'Email' },
]
const tone: Record<DeliveryRow['status'], string> = {
  pending: 'text-muted', sent: 'text-success', failed: 'text-error', skipped_no_consent: 'text-warning',
  skipped_invalid_address: 'text-warning', cancelled: 'text-muted',
}
const time = (iso: string) => new Date(iso).toLocaleTimeString('en-GB')
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="flex flex-wrap gap-2">
      <USelect v-model="filter.status" :items="statuses" value-key="value" size="sm" class="w-40" />
      <USelect v-model="filter.channel" :items="channels" value-key="value" size="sm" class="w-36" />
      <UInput v-model="person" icon="i-lucide-search" placeholder="Name or #id" size="sm" class="w-48" />
    </div>
    <div class="rounded-md ring ring-default overflow-hidden text-sm">
      <div class="grid grid-cols-[minmax(8rem,1.4fr)_3.5rem_7rem_minmax(5rem,1fr)_2.5rem_4.5rem] gap-2 px-3 py-1.5 bg-elevated text-xs text-muted">
        <span>Person</span><span>Channel</span><span>Status</span><span>Detail</span><span>Calls</span><span>At</span>
      </div>
      <template v-for="r in rows" :key="r.id">
        <button type="button" class="w-full grid grid-cols-[minmax(8rem,1.4fr)_3.5rem_7rem_minmax(5rem,1fr)_2.5rem_4.5rem] gap-2 px-3 py-1.5 text-start border-t border-default hover:bg-elevated/60"
          @click="open = open === r.id ? 0 : r.id">
          <span class="truncate" :title="`#${r.contact_id} · ${r.person.city} · ${r.channel === 'sms' ? r.person.phone : r.person.email}`">
            {{ r.person.name || `#${r.contact_id}` }} <span class="text-xs text-muted">{{ r.channel === 'sms' ? r.person.phone : r.person.email }}</span>
          </span>
          <span class="uppercase text-xs">{{ r.channel }}</span>
          <span :class="tone[r.status]" class="truncate">{{ r.status.replaceAll('_', ' ') }}</span>
          <span class="truncate text-muted" :title="r.detail || r.provider_id">{{ r.detail || r.provider_id }}</span>
          <span class="tabular-nums">{{ r.attempts }}</span>
          <span class="tabular-nums text-muted">{{ time(r.updated_at) }}</span>
        </button>
        <div v-if="open === r.id" class="px-3 py-2 border-t border-default bg-elevated/40 text-xs">
          <p v-if="!attempts.data.value?.length" class="text-muted">No provider call.</p>
          <div v-for="a in attempts.data.value ?? []" :key="a.at" class="grid grid-cols-[3rem_6rem_1fr_4rem_5rem] gap-2">
            <span class="text-muted">#{{ a.attempt }}</span><span>{{ a.outcome }}</span>
            <span class="truncate" :title="a.detail">{{ a.detail }}</span>
            <span class="tabular-nums text-muted">{{ a.duration_ms }} ms</span><span class="tabular-nums text-muted">{{ time(a.at) }}</span>
          </div>
        </div>
      </template>
      <p v-if="!rows.length && !list.isPending.value" class="px-3 py-3 text-muted border-t border-default">None.</p>
    </div>
    <UButton v-if="list.hasNextPage.value" label="More" variant="ghost" size="sm" class="self-start"
      :loading="list.isFetchingNextPage.value" :disabled="list.isFetchingNextPage.value" @click="list.fetchNextPage()" />
    <span class="text-xs text-muted">{{ fmt(rows.length) }} shown</span>
  </div>
</template>
