<script setup lang="ts">
// Where the brief is in the whole flow, always in view (sticky): each step says its state in a word
// or a number, and a click opens its page (and scrolls to it on the brief page).
import type { StepperItem } from '@nuxt/ui'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { pageOf } from '@/steps'

export type Step = { id: string; title: string; icon: string; note: string }
// briefId: 0 on the new-brief screen (nothing to open yet).
const props = defineProps<{ steps: Step[]; current: number; briefId?: number }>()
const router = useRouter()

const items = computed<StepperItem[]>(() =>
  props.steps.map((s) => ({ title: s.title, description: s.note, icon: s.icon, value: s.id })))

function go(i: string | number | undefined): void {
  const s = props.steps.find((x) => x.id === i) ?? props.steps[Number(i)]
  if (!s || !props.briefId) return
  const page = pageOf[s.id] ?? 'brief'
  router.push({ name: page, params: { id: props.briefId }, hash: page === 'brief' ? `#step-${s.id}` : '' })
}
</script>

<template>
  <div class="sticky -top-4 sm:-top-6 z-20 -mx-4 sm:-mx-6 -mt-4 sm:-mt-6 px-4 sm:px-6 py-3 bg-default/85 backdrop-blur border-b border-default">
    <UStepper :items="items" :model-value="steps[current]?.id" size="xs" class="w-full" @update:model-value="go" />
  </div>
</template>
