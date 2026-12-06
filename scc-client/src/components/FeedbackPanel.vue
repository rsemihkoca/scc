<script setup lang="ts">
import type { Feedback } from '../api'

defineProps<{ feedback: Feedback; hideUnmapped?: boolean }>() // hidden when the page shows it on top
</script>

<template>
  <!-- Only what the rule cannot show: what was not applied, and words meant for the message. What is
       counted is shown from the rule itself (AudiencePanel), never from the AI's own description (D22). -->
  <div v-if="(!hideUnmapped && feedback.unmapped.length) || feedback.content.length" class="flex flex-col gap-3">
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
