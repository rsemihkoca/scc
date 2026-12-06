<script setup lang="ts">
// How the audience narrows on one channel. Every bar is drawn on the same scale (everyone = full
// width), so the eye sees the shrinking: the coloured part is who is still in after the step, the
// grey part is who the step removed, and nothing is drawn past what reached the step.
import { fmt, type Funnel } from '../api'

defineProps<{ funnel: Funnel }>()

const w = (n: number, everyone: number): string => (everyone === 0 ? '0%' : `${(n / everyone) * 100}%`)
const pct = (n: number, of: number): string => (of === 0 ? '0%' : `${Math.round((n / of) * 100)}%`)
</script>

<template>
  <div class="flex flex-col gap-3 text-sm">
    <div class="flex flex-col gap-1">
      <div class="flex justify-between"><span class="text-muted">Everyone</span><span class="font-semibold tabular-nums">{{ fmt(funnel.everyone) }}</span></div>
      <div class="h-3 rounded-sm bg-primary" />
    </div>

    <div v-for="(s, i) in funnel.steps" :key="i" class="flex flex-col gap-1">
      <div class="flex justify-between gap-3">
        <span class="min-w-0 text-highlighted">{{ s.label }}</span>
        <span class="shrink-0 font-semibold tabular-nums">{{ fmt(s.count) }}</span>
      </div>
      <div class="relative h-3" role="img"
        :aria-label="`${fmt(s.count)} remain, ${fmt((i ? funnel.steps[i - 1].count : funnel.everyone) - s.count)} removed`">
        <div class="absolute inset-y-0 start-0 rounded-sm bg-accented" :style="{ width: w(i ? funnel.steps[i - 1].count : funnel.everyone, funnel.everyone) }" />
        <div class="absolute inset-y-0 start-0 rounded-sm bg-primary" :style="{ width: w(s.count, funnel.everyone) }" />
      </div>
      <div class="text-xs text-muted">
        keeps {{ pct(s.count, i ? funnel.steps[i - 1].count : funnel.everyone) }} · removes
        {{ fmt((i ? funnel.steps[i - 1].count : funnel.everyone) - s.count) }}
      </div>
    </div>
  </div>
</template>
