<script setup lang="ts">
import { computed } from 'vue'
import { fmt, type Audience } from '../api'
import Funnel from './Funnel.vue'

const props = defineProps<{ audience: Audience }>()

// The headline is who can actually be reached on the channels the brief asked for.
const channels = computed(() => (props.audience.channels.length ? props.audience.channels : (['sms', 'email'] as const)))
const reachable = computed(() => {
  const c = props.audience.counts
  if (channels.value.length === 2) return c.sms + c.email - c.both
  return channels.value[0] === 'sms' ? c.sms : c.email
})
const channelText = computed(() => (channels.value.length === 2 ? 'by SMS or email' : `by ${channels.value[0] === 'sms' ? 'SMS' : 'email'} only`))
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <UCard class="col-span-2">
        <div class="text-xs text-muted">Reachable {{ channelText }}</div>
        <div class="text-3xl font-bold text-highlighted tabular-nums">{{ fmt(reachable) }}</div>
        <div class="text-xs text-muted">of {{ fmt(audience.counts.total) }} matching people; the rest have not given consent</div>
      </UCard>
      <UCard :class="{ 'opacity-40': !channels.includes('sms') }">
        <div class="text-xs text-muted">SMS consent</div>
        <div class="text-xl font-bold text-highlighted tabular-nums">{{ fmt(audience.counts.sms) }}</div>
      </UCard>
      <UCard :class="{ 'opacity-40': !channels.includes('email') }">
        <div class="text-xs text-muted">Email consent</div>
        <div class="text-xl font-bold text-highlighted tabular-nums">{{ fmt(audience.counts.email) }}</div>
      </UCard>
    </div>

    <UAlert v-if="audience.minors > 0" color="warning" variant="subtle" icon="i-lucide-baby"
      :title="`${fmt(audience.minors)} people in this audience are under 18`"
      description="They are not removed. Check that the campaign and its message are suitable for minors before you send it." />

    <UAlert v-for="(w, i) in audience.warnings" :key="i" color="warning" variant="subtle" :title="w" />

    <div class="grid gap-4" :class="(audience.funnels ?? []).length > 1 ? 'md:grid-cols-2' : ''">
      <UCard v-for="f in audience.funnels ?? []" :key="f.channel">
        <template #header>
          <span class="font-semibold">{{ f.channel === 'sms' ? 'SMS' : 'Email' }}: how the audience narrows</span>
        </template>
        <Funnel :funnel="f" />
      </UCard>
    </div>
  </div>
</template>
