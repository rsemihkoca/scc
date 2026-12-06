<script setup lang="ts">
// How the audience narrows: one row per filter, in order. Each row says what the filter keeps (in
// full words), how many people are left and how many it removed; the bar is relative to everyone.
// The last stage (consent) is shown as one split bar. Readable as plain text and on a phone.
import { computed } from 'vue'
import { fmt, type Stage } from '../api'

const props = defineProps<{ stages: Stage[]; conditions: string[] }>()

type Row = { label: string; what: string; entering: number; kept: number; dropped: { label: string; count: number }[] }

const sum = (xs: { count: number }[]): number => xs.reduce((n, x) => n + x.count, 0)

const filters = computed(() => props.stages.slice(0, -1))
const consent = computed(() => props.stages.at(-1))
const everyone = computed(() => (props.stages.length ? sum(props.stages[0].segments) : 0))

const rows = computed<Row[]>(() =>
  filters.value.map((st, i) => ({
    label: st.label,
    what: props.conditions[i] ?? st.segments.filter((s) => s.kept).map((s) => s.label).join(', '),
    entering: sum(st.segments),
    kept: sum(st.segments.filter((s) => s.kept)),
    dropped: st.segments.filter((s) => !s.kept && s.count > 0),
  })),
)

const pct = (n: number, of: number): string => (of === 0 ? '0%' : `${Math.round((n / of) * 100)}%`)
const width = (n: number): string => (everyone.value === 0 ? '0%' : `${Math.max((n / everyone.value) * 100, n > 0 ? 0.5 : 0)}%`)
</script>

<template>
  <div class="flex flex-col gap-4 text-sm">
    <div class="flex items-baseline justify-between">
      <span class="text-muted">Everyone</span>
      <span class="font-semibold tabular-nums">{{ fmt(everyone) }}</span>
    </div>

    <div v-for="(r, i) in rows" :key="i" class="flex flex-col gap-1.5">
      <div class="flex items-baseline justify-between gap-3">
        <span class="min-w-0">
          <span class="text-muted me-1.5">{{ i + 1 }}. {{ r.label }}</span>
          <span class="text-highlighted">{{ r.what }}</span>
        </span>
        <span class="shrink-0 font-semibold tabular-nums">{{ fmt(r.kept) }}</span>
      </div>
      <div class="h-2.5 rounded-full bg-elevated overflow-hidden" role="img" :aria-label="`${fmt(r.kept)} of ${fmt(everyone)}`">
        <div class="h-full rounded-full bg-primary" :style="{ width: width(r.kept) }" />
      </div>
      <div class="text-xs text-muted">
        keeps {{ pct(r.kept, r.entering) }} of {{ fmt(r.entering) }} · removes {{ fmt(r.entering - r.kept) }}
        <template v-if="r.dropped.length > 1">
          ({{ r.dropped.map((d) => `${d.label} ${fmt(d.count)}`).join(' · ') }})
        </template>
      </div>
    </div>

    <div v-if="consent" class="flex flex-col gap-1.5 pt-2 border-t border-default">
      <span class="text-muted">{{ consent.label }}</span>
      <div class="flex h-2.5 rounded-full overflow-hidden bg-elevated">
        <div v-for="(s, i) in consent.segments" :key="i" class="h-full"
          :class="s.kept ? ['bg-primary', 'bg-primary/70', 'bg-primary/45'][i] ?? 'bg-primary/30' : 'bg-accented'"
          :style="{ width: pct(s.count, sum(consent.segments)) }" />
      </div>
      <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs">
        <span v-for="(s, i) in consent.segments" :key="i" :class="s.kept ? 'text-highlighted' : 'text-muted line-through'">
          {{ s.label }} {{ fmt(s.count) }}
        </span>
      </div>
    </div>

    <p v-if="!rows.length" class="text-muted">No filter: every contact.</p>
  </div>
</template>
