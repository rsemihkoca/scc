<script setup lang="ts">
// Where the brief is in the whole flow, on the top bar: a line fills up to the step the brief has
// reached (it grows as the brief moves on), and the step being looked at is ringed. Each step says
// its state in a word or a number; a click opens its page.
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { pageOf } from '@/steps'

export type Step = { id: string; title: string; icon: string; note: string }
// current: the step the brief has reached; viewing: the step on screen; briefUid: none on the new-brief screen.
const props = defineProps<{ steps: Step[]; current: number; viewing: number; briefUid?: string }>()
const router = useRouter()

const fill = computed(() => (props.steps.length > 1 ? (props.current / (props.steps.length - 1)) * 100 : 0))

function go(i: number): void {
  const s = props.steps[i]
  if (!s || !props.briefUid || i > props.current) return // a step not reached yet has nothing to show
  const page = pageOf[s.id] ?? 'brief'
  router.push({ name: page, params: { uid: props.briefUid }, hash: page === 'brief' ? `#step-${s.id}` : '' })
}
</script>

<template>
  <nav class="relative w-full px-4" aria-label="Steps">
    <!-- the track and how far the brief has got -->
    <div class="absolute top-3.5 inset-x-[calc(1rem+8.33%)] h-0.5 rounded bg-accented">
      <div class="h-full rounded bg-primary transition-[width] duration-700 ease-out" :style="{ width: `${fill}%` }" />
    </div>
    <ol class="relative grid" :style="{ gridTemplateColumns: `repeat(${steps.length}, minmax(0, 1fr))` }">
      <li v-for="(s, i) in steps" :key="s.id" class="flex flex-col items-center min-w-0">
        <button type="button" :disabled="i > current || !briefUid" :aria-current="i === viewing ? 'step' : undefined"
          class="size-7 rounded-full grid place-items-center transition-all duration-300"
          :class="[
            i <= current ? 'bg-primary text-inverted' : 'bg-elevated text-dimmed ring-1 ring-default',
            i === viewing ? 'ring-4 ring-primary/30 scale-110' : '',
            i <= current && briefUid ? 'cursor-pointer hover:scale-110' : 'cursor-default',
          ]"
          @click="go(i)">
          <UIcon :name="s.icon" class="size-4" />
        </button>
        <span class="mt-1 text-[11px] leading-tight truncate max-w-full transition-colors"
          :class="i === viewing ? 'text-highlighted font-semibold' : 'text-muted'">{{ s.title }}</span>
      </li>
    </ol>
  </nav>
</template>
