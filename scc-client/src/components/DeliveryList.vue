<script setup lang="ts">
import { deliveryLabel, deliveryTone, toneText } from '@/theme'
// A campaign's deliveries, filtered by status and channel, newest first; open one to see every
// provider call it took, and retry it if it failed (or retry every failed one). Loads more as it is
// scrolled; refreshes while the campaign sends.
import { computed, reactive, ref, watch } from 'vue'
import { useInfiniteQuery, useQuery } from '@tanstack/vue-query'
import { useInfiniteScroll } from '@vueuse/core'
import { api, fmt, type DeliveryFilter, type DeliveryRow } from '@/api'

// failed: how many failed (for "Retry all failed"); retry: send these again (none: every failed one).
const props = defineProps<{ campaignId: number; live: boolean; failed: number; retrying: boolean }>()
const emit = defineEmits<{ retry: [ids: number[]] }>()
// The selects hold "all" for no filter (a select item cannot have an empty value); the API gets ''.
const statusPick = ref<string>('all')
const channelPick = ref<string>('all')
const filter = reactive<DeliveryFilter>({ status: '', channel: '', person: '' })
watch(statusPick, (v) => { filter.status = (v === 'all' ? '' : v) as DeliveryFilter['status'] })
watch(channelPick, (v) => { filter.channel = (v === 'all' ? '' : v) as DeliveryFilter['channel'] })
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

// The next page loads by itself when the list is scrolled near its end (no "More" to click).
const scroller = ref<HTMLElement>()
useInfiniteScroll(scroller, () => list.fetchNextPage(), {
  distance: 200,
  canLoadMore: () => !!list.hasNextPage.value && !list.isFetchingNextPage.value,
})

const open = ref(0)
const attempts = useQuery({
  queryKey: computed(() => ['attempts', open.value]),
  queryFn: () => api.attempts(open.value),
  enabled: computed(() => open.value > 0),
})

const statuses: { value: string; label: string }[] = [
  { value: 'all', label: 'All statuses' },
  ...(Object.keys(deliveryLabel) as DeliveryRow['status'][]).map((value) => ({ value, label: deliveryLabel[value] })),
]
const channels: { value: string; label: string }[] = [
  { value: 'all', label: 'All channels' }, { value: 'sms', label: 'SMS' }, { value: 'email', label: 'Email' },
]
const time = (iso: string) => new Date(iso).toLocaleTimeString('en-GB')
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="flex flex-wrap gap-2">
      <USelect v-model="statusPick" :items="statuses" value-key="value" size="sm" class="w-40" />
      <USelect v-model="channelPick" :items="channels" value-key="value" size="sm" class="w-36" />
      <UInput v-model="person" icon="i-lucide-search" placeholder="Name or contact #id" size="sm" class="w-48" />
      <UButton v-if="failed > 0" class="ms-auto" size="sm" icon="i-lucide-rotate-cw" :label="`Retry all failed (${fmt(failed)})`"
        :loading="retrying" :disabled="retrying" @click="emit('retry', [])" />
    </div>
    <!-- The list scrolls inside itself, the page does not (header row stays). -->
    <div ref="scroller" class="rounded-md ring ring-default overflow-auto max-h-[calc(100dvh-24rem)] min-h-48 text-sm">
      <div class="sticky top-0 z-10 grid grid-cols-[minmax(8rem,1.4fr)_3.5rem_7rem_minmax(5rem,1fr)_2.5rem_4.5rem] gap-2 px-3 py-1.5 bg-elevated text-xs text-muted">
        <span>Person</span><span>Channel</span><span>Status</span><span>Detail</span><span>Calls</span><span>At</span>
      </div>
      <template v-for="r in rows" :key="r.id">
        <button type="button" class="w-full grid grid-cols-[minmax(8rem,1.4fr)_3.5rem_7rem_minmax(5rem,1fr)_2.5rem_4.5rem] gap-2 px-3 py-1.5 text-start border-t border-default hover:bg-elevated/60"
          @click="open = open === r.id ? 0 : r.id">
          <span class="truncate" :title="`#${r.contact_id} · ${r.person.city} · ${r.channel === 'sms' ? r.person.phone : r.person.email}`">
            {{ r.person.name || `#${r.contact_id}` }} <span class="text-xs text-muted">{{ r.channel === 'sms' ? r.person.phone : r.person.email }}</span>
          </span>
          <span class="uppercase text-xs">{{ r.channel }}</span>
          <span :class="toneText[deliveryTone[r.status]]" class="truncate">{{ deliveryLabel[r.status] }}</span>
          <span class="truncate text-muted" :title="r.detail || r.provider_id">{{ r.detail || r.provider_id }}</span>
          <span class="tabular-nums">{{ r.attempts }}</span>
          <span class="tabular-nums text-muted">{{ time(r.updated_at) }}</span>
        </button>
        <div v-if="open === r.id" class="px-3 py-2 border-t border-default bg-elevated/40 text-xs flex flex-col gap-1">
          <div v-if="r.status === 'failed'" class="flex justify-end">
            <UButton size="xs" icon="i-lucide-rotate-cw" label="Retry this delivery" :loading="retrying" :disabled="retrying"
              @click="emit('retry', [r.id])" />
          </div>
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
    <span class="flex items-center gap-2 text-xs text-muted">
      {{ fmt(rows.length) }} shown
      <template v-if="list.isFetchingNextPage.value"><UIcon name="i-lucide-loader-circle" class="size-3.5 animate-spin" /> loading more</template>
    </span>
  </div>
</template>
