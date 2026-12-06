<script setup lang="ts">
// The audience of a ready brief: who can be reached, the rule in words (each condition with what
// it filters on), warnings, and how the audience narrows on each channel.
import { computed } from 'vue'
import { fmt, type Audience } from '@/api'
import Funnel from '@/components/Funnel.vue'

const props = defineProps<{ audience: Audience }>()

// The headline is who can actually be reached on the channels the brief asked for.
const channels = computed(() => (props.audience.channels.length ? props.audience.channels : (['sms', 'email'] as const)))
const reachable = computed(() => {
  const c = props.audience.counts
  if (channels.value.length === 2) return c.sms + c.email - c.both
  return channels.value[0] === 'sms' ? c.sms : c.email
})
// Plans written before kinds existed have none: those rows show no badge.
const kind = (i: number): string => props.audience.kinds?.[i] ?? ''
const consentText = computed(() => (channels.value.length === 2 ? 'SMS or email' : channels.value[0] === 'sms' ? 'SMS' : 'email'))
const channelText = computed(() => (channels.value.length === 2 ? 'by SMS or email' : `by ${channels.value[0] === 'sms' ? 'SMS' : 'email'} only`))
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <UCard class="col-span-2">
        <div class="flex items-center gap-1 text-xs text-muted">
          Reachable {{ channelText }}
          <UTooltip text="People matching the rule who consent to at least one of the brief's channels, counted now.">
            <UIcon name="i-lucide-info" class="size-3.5" />
          </UTooltip>
        </div>
        <div class="text-3xl font-bold text-highlighted tabular-nums">{{ fmt(reachable) }}</div>
        <div class="text-xs text-muted">of {{ fmt(audience.counts.total) }} matching</div>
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

    <!-- The rule in words, written by code from the rule itself: what is counted, exactly (D22). -->
    <UCard>
      <template #header><span class="font-semibold">Who is counted</span></template>
      <p v-if="!audience.conditions.length" class="text-sm font-medium text-warning">Everyone: the rule has no filter.</p>
      <ul v-else class="flex flex-col gap-1.5 text-sm text-highlighted">
        <li v-for="(c, i) in audience.conditions" :key="i" class="flex items-center gap-2 min-w-0">
          <UBadge v-if="kind(i)" :label="kind(i)" variant="soft" color="neutral" size="sm" class="w-20 justify-center shrink-0" />
          <span class="truncate" :title="c">{{ c }}</span>
        </li>
      </ul>
      <div class="flex items-center gap-2 mt-1.5 text-sm text-muted">
        <UBadge label="Consent" variant="soft" color="primary" size="sm" class="w-20 justify-center shrink-0" />
        <span>{{ consentText }}</span>
      </div>
    </UCard>

    <UAlert v-if="audience.minors > 0" color="warning" variant="subtle" icon="i-lucide-baby"
      :title="`${fmt(audience.minors)} people in this audience are under 18`"
      description="Not removed: check the campaign suits minors." />

    <UAlert v-for="(w, i) in audience.warnings" :key="i" color="warning" variant="subtle" :title="w" />

    <div class="grid gap-4" :class="(audience.funnels ?? []).length > 1 ? 'md:grid-cols-2' : ''">
      <UCard v-for="f in audience.funnels ?? []" :key="f.channel">
        <template #header>
          <span class="font-semibold">{{ f.channel === 'sms' ? 'SMS' : 'Email' }}: how the audience narrows</span>
        </template>
        <Funnel :funnel="f" :kinds="audience.kinds ?? []" />
      </UCard>
    </div>
  </div>
</template>
