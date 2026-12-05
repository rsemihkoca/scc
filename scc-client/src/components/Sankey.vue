<script setup lang="ts">
// The audience as a sankey. One column per filter, in funnel order, then consent. Every column has
// the same height: it is 100% of the people who reached that filter, split into segments (e.g.
// İstanbul / Ankara / İzmir / other cities). The kept segments (coloured) flow on to the next
// column; the dropped ones (grey) stop.
import { computed } from 'vue'
import { fmt, type Stage } from '../api'

const props = defineProps<{ stages: Stage[] }>()

const H = 260 // column height
const colW = 16
const gap = 2 // between segments
const top = 34
const labelW = 128 // room right of each column for segment labels
const W = computed(() => Math.max(1, props.stages.length) * (colW + labelW) + 40)

type Box = { y: number; h: number; label: string; count: number; kept: boolean }
type Col = { x: number; label: string; total: number; boxes: Box[]; keptTop: number; keptBottom: number }

const cols = computed<Col[]>(() =>
  props.stages.map((st, i) => {
    const total = st.segments.reduce((n, s) => n + s.count, 0)
    const usable = H - gap * Math.max(0, st.segments.length - 1)
    let y = top
    const boxes = st.segments.map((s) => {
      const h = total === 0 ? usable / st.segments.length : Math.max(1, (s.count / total) * usable)
      const b = { y, h, label: s.label, count: s.count, kept: s.kept }
      y += h + gap
      return b
    })
    const kept = boxes.filter((b) => b.kept)
    return {
      x: 20 + i * (colW + labelW),
      label: st.label,
      total,
      boxes,
      keptTop: kept.length ? kept[0]!.y : top,
      keptBottom: kept.length ? kept[kept.length - 1]!.y + kept[kept.length - 1]!.h : top,
    }
  }),
)

// A band from the kept block of one column to the whole of the next.
const bands = computed(() =>
  cols.value.slice(1).map((c, i) => {
    const p = cols.value[i]!
    const x0 = p.x + colW
    const x1 = c.x
    const m = (x0 + x1) / 2
    const bottom = top + H
    return `M${x0},${p.keptTop} C${m},${p.keptTop} ${m},${top} ${x1},${top} L${x1},${bottom} C${m},${bottom} ${m},${p.keptBottom} ${x0},${p.keptBottom} Z`
  }),
)

const short = (s: string, n = 22): string => (s.length > n ? s.slice(0, n - 1) + '…' : s)
</script>

<template>
  <div class="overflow-x-auto">
    <svg :viewBox="`0 0 ${W} ${H + top + 12}`" :style="{ minWidth: `${Math.min(W, 900)}px` }" class="w-full" role="img"
      aria-label="How the audience narrows, filter by filter">
      <path v-for="(d, i) in bands" :key="'band' + i" :d="d" class="fill-primary/20" />
      <g v-for="(c, ci) in cols" :key="'col' + ci">
        <text :x="c.x" :y="14" class="fill-current text-[11px] font-semibold">{{ c.label }}</text>
        <text :x="c.x" :y="27" class="fill-current text-[10px] opacity-60">{{ fmt(c.total) }}</text>
        <g v-for="(b, bi) in c.boxes" :key="'box' + bi">
          <rect :x="c.x" :y="b.y" :width="colW" :height="b.h" rx="2"
            :class="b.kept ? 'fill-primary' : 'fill-neutral-300 dark:fill-neutral-700'">
            <title>{{ b.label }}: {{ fmt(b.count) }}</title>
          </rect>
          <text v-if="b.h >= 11 || b.kept" :x="c.x + colW + 4" :y="b.y + Math.min(Math.max(b.h / 2, 4), 12) + 3"
            class="fill-current text-[10px]" :class="b.kept ? '' : 'opacity-60'">
            {{ short(b.label) }} · {{ fmt(b.count) }}
          </text>
        </g>
      </g>
    </svg>
  </div>
</template>
