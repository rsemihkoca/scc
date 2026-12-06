<script setup lang="ts">
// Where the brief is in the whole flow, always in view (sticky): each step says its state in a word
// or a number, and a click scrolls to it.
import type { StepperItem } from '@nuxt/ui'
import { computed } from 'vue'
import { useRouter } from 'vue-router'

export type Step = { id: string; title: string; icon: string; note: string }
// briefId: steps link across the brief's two pages (sending has its own); 0 on the new-brief screen.
const props = defineProps<{ steps: Step[]; current: number; briefId?: number }>()
const router = useRouter()

const items = computed<StepperItem[]>(() =>
  props.steps.map((s) => ({ title: s.title, description: s.note, icon: s.icon, value: s.id })))

function go(i: string | number | undefined): void {
  const s = props.steps.find((x) => x.id === i) ?? props.steps[Number(i)]
  if (!s || !props.briefId) return
  if (s.id === 'send') {
    router.push({ name: 'sending', params: { id: props.briefId } })
  } else {
    router.push({ name: 'brief', params: { id: props.briefId }, hash: `#step-${s.id}` })
  }
}
</script>

<template>
  <div class="sticky top-0 z-20 -mx-4 px-4 py-3 bg-default/85 backdrop-blur border-b border-default">
    <UStepper :items="items" :model-value="steps[current]?.id" size="xs" class="w-full" @update:model-value="go" />
  </div>
</template>
