<script setup lang="ts">
// Where the brief is in the whole flow, always in view (on the top bar, App.vue): each step says its state in a word
// or a number, and a click opens its page (and scrolls to it on the brief page).
import type { StepperItem } from '@nuxt/ui'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { pageOf } from '@/steps'

export type Step = { id: string; title: string; icon: string; note: string }
// briefUid: none on the new-brief screen (nothing to open yet).
const props = defineProps<{ steps: Step[]; current: number; briefUid?: string }>()
const router = useRouter()

const items = computed<StepperItem[]>(() =>
  props.steps.map((s) => ({ title: s.title, description: s.note, icon: s.icon, value: s.id })))

function go(i: string | number | undefined): void {
  const s = props.steps.find((x) => x.id === i) ?? props.steps[Number(i)]
  if (!s || !props.briefUid) return
  const page = pageOf[s.id] ?? 'brief'
  router.push({ name: page, params: { uid: props.briefUid }, hash: page === 'brief' ? `#step-${s.id}` : '' })
}
</script>

<template>
  <UStepper :items="items" :model-value="steps[current]?.id" size="sm" class="w-full" :ui="{ title: 'text-xs leading-tight', description: 'text-[11px] leading-tight', header: 'gap-0' }"
    @update:model-value="go" />
</template>
