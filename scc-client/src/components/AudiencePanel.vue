<script setup lang="ts">
import { fmt, type Audience } from '../api'
import Sankey from './Sankey.vue'

defineProps<{ audience: Audience }>()
const wants = (a: Audience, ch: 'sms' | 'email'): boolean => a.channels.length === 0 || a.channels.includes(ch)
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="grid grid-cols-3 gap-3">
      <UCard>
        <div class="text-xs text-muted">Matching people</div>
        <div class="text-2xl font-bold text-highlighted">{{ fmt(audience.counts.total) }}</div>
      </UCard>
      <UCard :class="{ 'opacity-40': !wants(audience, 'sms') }">
        <div class="text-xs text-muted">SMS (consent granted)</div>
        <div class="text-2xl font-bold text-highlighted">{{ fmt(audience.counts.sms) }}</div>
      </UCard>
      <UCard :class="{ 'opacity-40': !wants(audience, 'email') }">
        <div class="text-xs text-muted">Email (consent granted)</div>
        <div class="text-2xl font-bold text-highlighted">{{ fmt(audience.counts.email) }}</div>
      </UCard>
    </div>

    <UCard>
      <template #header><span class="font-semibold">How the audience narrows</span></template>
      <Sankey :stages="audience.stages" />
    </UCard>

    <UCard>
      <template #header><span class="font-semibold">Rule</span></template>
      <p v-if="!audience.conditions.length" class="text-sm text-muted">No filter: every contact.</p>
      <ul class="list-disc ps-5 text-sm">
        <li v-for="(c, i) in audience.conditions" :key="i">{{ c }}</li>
      </ul>
      <p v-if="audience.channels.length" class="text-sm text-muted mt-2">Channels: {{ audience.channels.join(', ') }}</p>
      <UAlert v-for="(w, i) in audience.warnings" :key="i" class="mt-3" color="warning" variant="subtle" :title="w" />
    </UCard>
  </div>
</template>
