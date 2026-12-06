<script setup lang="ts">
// The open brief's flow as a menu in the sidebar: one row per step. Done steps carry a check, the
// next one a dot, the step on screen is highlighted, and every step up to the next one to do opens its page; the
// rest wait (dimmed) until the brief gets there.
import { useRouter } from 'vue-router'
import { pageOf, type Step } from '@/steps'

// current: the furthest step the brief has got to; viewing: the step on screen.
const props = defineProps<{ steps: Step[]; current: number; viewing: number; briefUid: string }>()
const router = useRouter()
const open = (i: number) => i <= props.current + 1 && !props.steps[i]?.skipped

function go(i: number): void {
  const s = props.steps[i]
  if (!s || !open(i)) return
  // Clarify while questions are open shows them (the brief page); once answered, it goes back to the
  // brief's first step like Brief does.
  const page = s.id === 'clarify' && props.current === 1 ? 'brief' : (pageOf[s.id] ?? 'brief')
  router.push({ name: page, params: { uid: props.briefUid }, hash: page === 'brief' ? `#step-${s.id}` : '' })
}
</script>

<template>
  <nav class="flex flex-col gap-0.5 text-sm" aria-label="Flow">
    <span class="px-2.5 py-1.5 text-xs font-semibold text-muted">This brief</span>
    <button v-for="(s, i) in steps" :key="s.id" type="button" :disabled="!open(i)"
      :aria-current="i === viewing ? 'step' : undefined"
      class="flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-start transition-colors duration-200"
      :class="[
        i === viewing ? 'bg-elevated text-highlighted' : open(i) ? 'text-default hover:bg-elevated/60' : 'text-dimmed cursor-default',
      ]"
      @click="go(i)">
      <UIcon :name="s.icon" class="size-4 shrink-0" :class="i === viewing ? 'text-primary' : ''" />
      <span class="flex-1 truncate">{{ s.title }}</span>
      <UIcon v-if="i <= current" name="i-lucide-check" class="size-3.5 text-primary" />
      <span v-else-if="i === current + 1" class="size-1.5 rounded-full bg-primary animate-pulse" aria-label="next" />
    </button>
  </nav>
</template>
