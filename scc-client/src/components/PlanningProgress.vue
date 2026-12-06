<script setup lang="ts">
// What a running attempt is doing, step by step, as the server reports it (polled while planning).
import { computed } from 'vue'
import AiOrb from '@/components/AiOrb.vue'

type Progress = { step: 'reading' | 'writing_rule' | 'counting' | 'counting_options'; done: number; total: number }
const props = defineProps<{ progress: Progress }>()

const order = computed(() =>
  props.progress.step === 'counting_options'
    ? (['reading', 'counting_options'] as const)
    : (['reading', 'writing_rule', 'counting'] as const))
const label = {
  reading: 'Reading the brief',
  writing_rule: 'Writing the audience rule',
  counting: 'Counting the audience',
  counting_options: 'Counting each option',
} as const
const state = (s: Progress['step']) => {
  const at = order.value.indexOf(props.progress.step as never)
  const i = order.value.indexOf(s as never)
  return i < at ? 'done' : i === at ? 'now' : 'next'
}
</script>

<template>
  <div class="flex items-center gap-4">
  <AiOrb busy :size="44" />
  <ul class="flex flex-col gap-1.5 text-sm">
    <li v-for="s in order" :key="s" class="flex items-center gap-2 transition-opacity duration-300"
      :class="{ 'opacity-40': state(s) === 'next' }">
      <UIcon v-if="state(s) === 'done'" name="i-lucide-check" class="text-success" />
      <UIcon v-else-if="state(s) === 'now'" name="i-lucide-loader-circle" class="text-primary animate-spin" />
      <UIcon v-else name="i-lucide-circle" class="text-dimmed" />
      <span :class="{ 'text-highlighted': state(s) === 'now' }">{{ label[s] }}</span>
      <span v-if="s === 'counting_options' && progress.total" class="text-muted tabular-nums">{{ progress.done }}/{{ progress.total }}</span>
    </li>
  </ul>
  </div>
</template>
