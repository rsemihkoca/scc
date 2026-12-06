<script setup lang="ts">
import type { Feedback } from '../api'

defineProps<{ feedback: Feedback; hideUnmapped?: boolean }>() // hidden when the page shows it on top
</script>

<template>
  <div v-if="feedback.mapped.length || feedback.assumptions.length || feedback.unmapped.length || feedback.content.length"
    class="flex flex-col gap-3">
    <UCard v-if="feedback.mapped.length">
      <template #header><span class="font-semibold">Understood</span></template>
      <ul class="list-disc ps-5 text-sm">
        <li v-for="(m, i) in feedback.mapped" :key="i"><b>“{{ m.phrase }}”</b> → {{ m.meaning }}</li>
      </ul>
    </UCard>
    <UCard v-if="feedback.assumptions.length">
      <template #header><span class="font-semibold">Assumptions</span></template>
      <ul class="list-disc ps-5 text-sm">
        <li v-for="(a, i) in feedback.assumptions" :key="i">{{ a }}</li>
      </ul>
    </UCard>
    <UAlert v-for="(u, i) in hideUnmapped ? [] : feedback.unmapped" :key="i" color="warning" variant="subtle" icon="i-lucide-circle-slash"
      :title="`Not applied: “${u.phrase}”`" :description="u.reason" />
    <UCard v-if="feedback.content.length">
      <template #header><span class="font-semibold">For the message</span></template>
      <ul class="list-disc ps-5 text-sm text-muted">
        <li v-for="(c, i) in feedback.content" :key="i">{{ c }}</li>
      </ul>
    </UCard>
  </div>
</template>
