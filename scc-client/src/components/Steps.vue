<script setup lang="ts">
// Where the marketer is in the whole flow. Steps after the audience are not built yet.
import type { StepperItem } from '@nuxt/ui'

defineProps<{ current: number }>()

const items: StepperItem[] = [
  { title: 'Brief', icon: 'i-lucide-pencil-line' },
  { title: 'Clarify', icon: 'i-lucide-circle-help' },
  { title: 'Audience', icon: 'i-lucide-users' },
  { title: 'Message', icon: 'i-lucide-message-square-text' },
  { title: 'Approve', icon: 'i-lucide-badge-check' },
  { title: 'Send', icon: 'i-lucide-send' },
]
</script>

<template>
  <UStepper :items="items" :model-value="current" disabled size="xs" class="w-full" />
</template>
