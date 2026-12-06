<script setup lang="ts">
// The audience of a ready brief: who can be reached, the rule in words (each condition with what
// it filters on), warnings, and how the audience narrows on each channel.
import { computed } from 'vue'
import { fmt, type Audience } from '@/api'
import Funnel from '@/components/Funnel.vue'
import Venn from '@/components/Venn.vue'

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
// The four parts: a channel the brief did not ask for is dimmed (its people are not messaged on it).
const cards = computed(() => {
  const c = props.audience.counts
  const sms = channels.value.includes('sms')
  const email = channels.value.includes('email')
  return [
    { region: 'sms' as const, label: 'Only SMS', icons: ['i-lucide-message-square'], count: c.sms - c.both, off: !sms },
    { region: 'email' as const, label: 'Only email', icons: ['i-lucide-mail'], count: c.email - c.both, off: !email },
    { region: 'both' as const, label: 'Both', icons: ['i-lucide-message-square', 'i-lucide-mail'], count: c.both, off: !(sms && email) },
    { region: 'all' as const, label: 'Total reach', icons: ['i-lucide-users'], count: reachable.value, off: false },
  ]
})
</script>

<template>
  <div class="flex flex-col gap-3">
    <!-- Who can be reached, split the way the channels split them: only SMS, only email, both,
         and everyone reachable. The Venn on each card lights its part. -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
      <UCard v-for="c in cards" :key="c.region" :class="{ 'opacity-40': c.off }" :ui="{ body: 'p-3 sm:p-3 flex flex-col gap-1' }">
        <div class="flex items-center justify-between">
          <span class="flex items-center gap-1.5 text-xs text-muted">
            <UIcon v-for="i in c.icons" :key="i" :name="i" class="size-4" />{{ c.label }}
          </span>
          <Venn :region="c.region" />
        </div>
        <div class="font-bold text-highlighted tabular-nums text-2xl">{{ fmt(c.count) }}</div>
        <UTooltip v-if="c.region === 'all'" text="Matching people who consent to at least one of the brief's channels, counted now.">
          <span class="flex items-center gap-1 text-xs text-muted w-fit">of {{ fmt(audience.counts.total) }} matching <UIcon name="i-lucide-info" class="size-3.5" /></span>
        </UTooltip>
      </UCard>
    </div>

    <UAlert v-if="audience.minors > 0" color="warning" variant="subtle" icon="i-lucide-baby"
      :title="`${fmt(audience.minors)} people in this audience are under 18`"
      description="Not removed: check the campaign suits minors." />

    <UAlert v-for="(w, i) in audience.warnings" :key="i" color="warning" variant="subtle" :title="w" />

    <div class="grid gap-3 lg:grid-cols-3 items-start">
    <!-- The rule in words, written by code from the rule itself: what is counted, exactly (D22). -->
    <UCard :ui="{ header: 'px-3 py-2 sm:px-4', body: 'p-3 sm:p-4' }" :class="{ 'lg:col-span-2': (audience.funnels ?? []).length < 2 }">
      <template #header><span class="font-semibold">Who is counted</span></template>
      <p v-if="!audience.conditions.length" class="text-sm font-medium text-warning">Everyone: the rule has no filter.</p>
      <ul v-else class="flex flex-col gap-1.5 text-sm text-highlighted">
        <li v-for="(c, i) in audience.conditions" :key="i" class="flex items-center gap-2 min-w-0">
          <UBadge v-if="kind(i)" :label="kind(i)" variant="soft" color="neutral" size="sm" class="w-20 justify-center shrink-0" />
          <span :title="c">{{ c }}</span>
        </li>
      </ul>
      <div class="flex items-center gap-2 mt-1.5 text-sm text-muted">
        <UBadge label="Consent" variant="soft" color="primary" size="sm" class="w-20 justify-center shrink-0" />
        <span>{{ consentText }}</span>
      </div>
    </UCard>

      <UCard v-for="f in audience.funnels ?? []" :key="f.channel" :ui="{ header: 'px-3 py-2 sm:px-4', body: 'p-3 sm:p-4' }">
        <template #header>
          <UTooltip :text="`How the audience narrows on ${f.channel === 'sms' ? 'SMS' : 'email'}`">
            <UIcon :name="f.channel === 'sms' ? 'i-lucide-message-square' : 'i-lucide-mail'" class="size-5 text-highlighted" />
          </UTooltip>
        </template>
        <Funnel :funnel="f" :kinds="audience.kinds ?? []" />
      </UCard>
    </div>
  </div>
</template>
