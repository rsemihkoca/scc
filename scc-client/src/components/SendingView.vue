<script setup lang="ts">
// The live sending of one brief's campaign, on its own page: progress per channel, controls, and
// the deliveries list with who they are for.
import { computed } from 'vue'
import type { BriefView } from '@/api'
import { useFlowSteps } from '@/steps'
import Steps from '@/components/Steps.vue'
import SendPanel from '@/components/SendPanel.vue'

const props = defineProps<{ view: BriefView }>()
const { steps, step, campaign } = useFlowSteps(computed(() => props.view))
</script>

<template>
  <div class="flex flex-col gap-4">
    <Steps :steps="steps" :current="step" :brief-id="view.brief.id" />
    <div class="flex items-center gap-2">
      <UButton :to="{ name: 'brief', params: { id: view.brief.id } }" icon="i-lucide-arrow-left" variant="ghost" size="sm" />
      <h1 class="text-xl font-bold text-highlighted truncate">Sending · Brief #{{ view.brief.id }}</h1>
    </div>
    <SendPanel v-if="campaign && campaign.status !== 'draft'" :campaign-id="campaign.id" :brief-id="view.brief.id" />
    <p v-else class="text-sm text-muted">Nothing is sending yet: approve the campaign first.</p>
  </div>
</template>
