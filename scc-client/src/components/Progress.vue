<script setup lang="ts">
// Where the brief is in the flow, as a thin strip at the foot of the sidebar: one segment per step,
// filled up to the step the brief has reached, the step on screen brighter. A segment opens its
// step's page; its name and state show on hover.
import { useRouter } from 'vue-router'
import { pageOf, type Step } from '@/steps'

// current: the step reached; viewing: the step on screen; briefUid: none on the new-brief screen.
const props = defineProps<{ steps: Step[]; current: number; viewing: number; briefUid?: string }>()
const router = useRouter()

function go(i: number): void {
  const s = props.steps[i]
  if (!s || !props.briefUid || i > props.current) return // a step not reached yet has nothing to show
  const page = pageOf[s.id] ?? 'brief'
  router.push({ name: page, params: { uid: props.briefUid }, hash: page === 'brief' ? `#step-${s.id}` : '' })
}
</script>

<template>
  <div class="flex flex-col gap-1.5 w-full" aria-label="Progress">
    <div class="flex items-center justify-between text-xs">
      <span class="flex items-center gap-1.5 text-highlighted font-medium">
        <UIcon :name="steps[viewing]?.icon ?? 'i-lucide-circle'" class="size-3.5 text-primary" />
        {{ steps[viewing]?.title }}
      </span>
      <span class="text-muted tabular-nums">{{ current + 1 }} / {{ steps.length }}</span>
    </div>
    <div class="flex gap-1">
      <UTooltip v-for="(s, i) in steps" :key="s.id" :text="`${s.title} · ${s.note}`">
        <button type="button" :aria-label="s.title" :aria-current="i === viewing ? 'step' : undefined"
          class="h-1.5 flex-1 rounded-full transition-all duration-500 ease-out"
          :class="[
            i <= current ? (i === viewing ? 'bg-primary' : 'bg-primary/50') : 'bg-accented',
            i === viewing ? 'h-2' : '',
            i <= current && briefUid ? 'cursor-pointer hover:bg-primary' : 'cursor-default',
          ]"
          @click="go(i)" />
      </UTooltip>
    </div>
  </div>
</template>
