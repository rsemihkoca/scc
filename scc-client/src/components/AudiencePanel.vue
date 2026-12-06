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
const funnelOf = (ch: 'sms' | 'email') => (props.audience.funnels ?? []).find((f) => f.channel === ch)

// The four parts: a channel the brief did not ask for is dimmed (its people are not messaged on it).
const cards = computed(() => {
  const c = props.audience.counts
  const sms = channels.value.includes('sms')
  const email = channels.value.includes('email')
  // One channel: everyone reached is on it ("only" means nothing when the other is not used), and
  // the parts that do not apply show "—", not a number.
  const one = !(sms && email)
  return [
    { region: 'sms' as const, label: one ? 'SMS' : 'Only SMS', icons: ['i-lucide-message-square'], count: one ? c.sms : c.sms - c.both, off: !sms, whole: one },
    { region: 'email' as const, label: one ? 'Email' : 'Only email', icons: ['i-lucide-mail'], count: one ? c.email : c.email - c.both, off: !email, whole: one },
    { region: 'both' as const, label: 'Both', icons: ['i-lucide-message-square', 'i-lucide-mail'], count: c.both, off: one, whole: false },
    { region: 'all' as const, label: 'Total reach', icons: ['i-lucide-users'], count: reachable.value, off: false, whole: false },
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
          <Venn :region="c.region" :whole="c.whole" />
        </div>
        <div class="font-bold text-highlighted tabular-nums text-2xl">{{ c.off ? '—' : fmt(c.count) }}</div>
        <UTooltip v-if="c.region === 'all'" text="Matching people who consent to at least one of the brief's channels, counted now.">
          <span class="flex items-center gap-1 text-xs text-muted w-fit">of {{ fmt(audience.counts.total) }} matching <UIcon name="i-lucide-info" class="size-3.5" /></span>
        </UTooltip>
      </UCard>
    </div>

    <UAlert v-if="audience.minors > 0" color="warning" variant="subtle" icon="i-lucide-baby"
      :title="`${fmt(audience.minors)} people in this audience are under 18`"
      description="Not removed: check the campaign suits minors." />

    <UAlert v-for="(w, i) in audience.warnings" :key="i" color="warning" variant="subtle" :title="w" />

    <!-- Always two columns, SMS on the left and email on the right; a channel the brief does not
         use keeps its place as an empty card, so the layout never moves. -->
    <div class="grid gap-3 md:grid-cols-2">
      <template v-for="ch in (['sms', 'email'] as const)" :key="ch">
        <UCard v-if="funnelOf(ch)" :ui="{ header: 'px-4 py-2', body: 'p-4' }">
          <template #header>
            <UTooltip :text="`How the audience narrows on ${ch === 'sms' ? 'SMS' : 'email'}`">
              <span class="flex items-center gap-2 font-semibold">
                <UIcon :name="ch === 'sms' ? 'i-lucide-message-square' : 'i-lucide-mail'" class="size-5 text-highlighted" />{{ ch === 'sms' ? 'SMS' : 'Email' }}
              </span>
            </UTooltip>
          </template>
          <Funnel :funnel="funnelOf(ch)!" :kinds="audience.kinds ?? []" />
        </UCard>
        <div v-else class="rounded-lg border border-dashed border-default flex flex-col items-center justify-center gap-2 p-6 text-sm text-muted min-h-40">
          <UIcon :name="ch === 'sms' ? 'i-lucide-message-square-off' : 'i-lucide-mail-x'" class="size-6 text-dimmed" />
          This brief does not use {{ ch === 'sms' ? 'SMS' : 'email' }}
        </div>
      </template>
    </div>
  </div>
</template>
