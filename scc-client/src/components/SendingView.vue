<script setup lang="ts">
// The live sending of one brief's campaign: progress per channel, controls, and the deliveries
// list with who they are for.
import type { BriefView } from '@/api'
import FlowPage from '@/components/FlowPage.vue'
import SendPanel from '@/components/SendPanel.vue'

defineProps<{ view: BriefView }>()
</script>

<template>
  <FlowPage v-slot="{ campaign }" :view="view" :title="`Sending · Brief #${view.brief.id}`">
    <SendPanel v-if="campaign && campaign.status !== 'draft'" :campaign-id="campaign.id" :brief-id="view.brief.id" />
    <p v-else class="text-sm text-muted">Nothing is sending yet: approve the campaign first.</p>
  </FlowPage>
</template>
