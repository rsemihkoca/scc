<script setup lang="ts">
// The message page: write, edit and check the SMS and email of a brief whose audience is ready.
import { computed } from 'vue'
import type { BriefView } from '@/api'
import FlowPage from '@/components/FlowPage.vue'
import CampaignPanel from '@/components/CampaignPanel.vue'

const props = defineProps<{ view: BriefView }>()
const outcome = computed(() => props.view.plan.outcome)
// What the brief said about the message itself (tone, offer): the AI writes with it.
const notes = computed(() => (outcome.value.status === 'ready' ? outcome.value.feedback.content : []))
</script>

<template>
  <FlowPage :view="view" :title="`Message · Brief #${view.brief.id}`">
    <CampaignPanel v-if="outcome.status === 'ready'" :brief-id="view.brief.id" :notes="notes" />
    <p v-else class="text-sm text-muted">The audience is not ready yet.
      <ULink :to="{ name: 'brief', params: { id: view.brief.id } }" class="text-primary">Back to the brief</ULink>
    </p>
  </FlowPage>
</template>
