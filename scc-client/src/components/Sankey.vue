<script setup lang="ts">
// The audience funnel as a sankey: one column per step, every column the same height (100% of
// contacts). Each column splits into "still in" and "filtered out"; a band carries the "still in"
// part to the next column.
import { computed } from 'vue'
import { fmt, type Step } from '../api'

const props = defineProps<{ steps: Step[] }>()

const W = 760
const pad = 40 // room for the first and last labels
const H = 220
const colW = 14
const top = 24

const cols = computed(() => {
  const total = props.steps[0]?.count || 1
  const n = props.steps.length
  const gap = n > 1 ? (W - colW) / (n - 1) : 0
  return props.steps.map((s, i) => ({
    x: i * gap,
    keep: (s.count / total) * H,
    label: s.label,
    count: s.count,
    pct: Math.round((s.count / total) * 1000) / 10,
  }))
})

const bands = computed(() =>
  cols.value.slice(1).map((c, i) => {
    const p = cols.value[i]
    const x0 = p.x + colW
    const x1 = c.x
    const mx = (x0 + x1) / 2
    return `M${x0},${top} C${mx},${top} ${mx},${top} ${x1},${top} L${x1},${top + c.keep} C${mx},${top + c.keep} ${mx},${top + p.keep} ${x0},${top + p.keep} Z`
  }),
)
</script>

<template>
  <div class="overflow-x-auto">
    <svg :viewBox="`${-pad} 0 ${W + 2 * pad} ${H + top + 28}`" class="w-full min-w-[560px]" role="img" aria-label="Audience funnel">
      <path v-for="(d, i) in bands" :key="'b' + i" :d="d" class="fill-primary/25" />
      <g v-for="(c, i) in cols" :key="'c' + i">
        <rect :x="c.x" :y="top" :width="colW" :height="H" class="fill-neutral-200 dark:fill-neutral-800" rx="2" />
        <rect :x="c.x" :y="top" :width="colW" :height="Math.max(c.keep, 1)" class="fill-primary" rx="2" />
        <text :x="c.x + colW / 2" :y="top - 8" text-anchor="middle" class="fill-current text-[11px] font-semibold">
          {{ fmt(c.count) }}
        </text>
        <text :x="c.x + colW / 2" :y="top + H + 16" text-anchor="middle" class="fill-current text-[10px] opacity-70">
          {{ c.pct }}%
        </text>
      </g>
    </svg>
    <ol class="mt-1 grid gap-1 text-xs text-muted" :style="{ gridTemplateColumns: `repeat(${cols.length}, minmax(0, 1fr))` }">
      <li v-for="(c, i) in cols" :key="'l' + i" class="leading-tight">{{ i === 0 ? c.label : '+ ' + c.label }}</li>
    </ol>
  </div>
</template>
