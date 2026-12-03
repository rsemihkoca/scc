<script setup lang="ts">
import type { Brief } from '../api'

defineProps<{ brief: Brief }>()

const when = (iso: string): string =>
  new Date(iso).toLocaleString('en-GB', { timeZone: 'Europe/Istanbul', dateStyle: 'medium', timeStyle: 'short' })
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-bold text-highlighted">Brief #{{ brief.id }}</h1>
      <UBadge :label="brief.status" variant="subtle" color="neutral" />
    </div>
    <UCard>
      <p class="whitespace-pre-wrap">{{ brief.text }}</p>
      <p class="text-xs text-muted mt-3">{{ when(brief.created_at) }}</p>
    </UCard>
  </div>
</template>
