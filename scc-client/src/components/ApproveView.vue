<script setup lang="ts">
// The approval page: the audience counted now, the warnings to accept, and the approval that
// freezes the messages and the recipients.
import { useCampaign } from '@/queries'
import { computed } from 'vue'
import type { BriefView } from '@/api'
import FlowPage from '@/components/FlowPage.vue'
import ReviewPanel from '@/components/ReviewPanel.vue'

const props = defineProps<{ view: BriefView }>()
const campaign = useCampaign(computed(() => props.view.brief.id))
const details = computed(() => (campaign.data.value?.kind === 'some' ? campaign.data.value.value : undefined))
// Ready: approved already (the panel shows it), or written with nothing that blocks approval.
const ready = computed(() => !!details.value && (details.value.campaign.status !== 'draft' ||
  (details.value.versions.length > 0 && details.value.problems.length === 0)))
</script>

<template>
  <FlowPage :view="view" :title="`Review and approve · Brief #${view.brief.id}`">
    <ReviewPanel v-if="details && ready" :details="details" :brief-id="view.brief.id" />
    <p v-else class="text-sm text-muted">The messages are not ready yet.
      <ULink :to="{ name: 'message', params: { id: view.brief.id } }" class="text-primary">Back to the message</ULink>
    </p>
  </FlowPage>
</template>
