<script setup lang="ts">
// The email as an inbox shows it, with a sample name in {{first_name}}.
import { computed } from 'vue'
import { fill } from '@/message'

const props = defineProps<{ subject: string; body: string; writing?: boolean }>()
const subject = computed(() => fill(props.subject))
const body = computed(() => fill(props.body))
</script>

<template>
  <div class="rounded-lg ring ring-default bg-default overflow-hidden">
    <div class="px-4 py-3 border-b border-default bg-elevated">
      <div class="text-xs text-muted">From: L'Oréal · To: Ayşe</div>
      <div class="font-semibold text-highlighted">
        <template v-for="(part, i) in subject" :key="i"><span :class="{ 'text-primary': part.name }">{{ part.text }}</span></template>
      </div>
    </div>
    <div class="px-4 py-4 text-sm whitespace-pre-wrap min-h-32">
      <template v-for="(part, i) in body" :key="i"><span :class="{ 'text-primary font-medium': part.name }">{{ part.text }}</span></template>
      <span v-if="writing" class="animate-pulse">▍</span>
    </div>
  </div>
</template>
