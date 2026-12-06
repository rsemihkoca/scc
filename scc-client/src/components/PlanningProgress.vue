<script setup lang="ts">
// What a running attempt is doing, as the server reports it (polled while planning): the steps
// appear one after another as they start, the finished ones checked, the running one working.
import { computed } from 'vue'
import Working from '@/components/Working.vue'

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
// Only what has started: done steps, then the one running.
const started = computed(() => order.value.slice(0, order.value.indexOf(props.progress.step as never) + 1))
const running = (s: Progress['step']) => s === props.progress.step
const text = (s: Progress['step']) =>
  s === 'counting_options' && props.progress.total ? `${label[s]} ${props.progress.done}/${props.progress.total}` : label[s]
</script>

<template>
  <TransitionGroup name="list" tag="ul" class="relative flex flex-col gap-2 text-sm">
    <li v-for="s in started" :key="s" class="flex items-center gap-2.5">
      <Working v-if="running(s)" :key="`w${s}`" :label="text(s)" />
      <template v-else>
        <UIcon name="i-lucide-check" class="size-4 text-primary" />
        <span class="text-muted">{{ label[s] }}</span>
      </template>
    </li>
  </TransitionGroup>
</template>
