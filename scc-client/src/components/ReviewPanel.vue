<script setup lang="ts">
// Before approval: the audience counted now (D19), and every warning the marketer must accept
// (D22, D28). Approval freezes the messages and the recipients (D17).
import { computed, ref, toRef } from 'vue'
import { api, errorText, fmt, type CampaignDetails } from '@/api'
import { useRouter } from 'vue-router'
import { useCampaignAction, useReview } from '@/queries'

const props = defineProps<{ details: CampaignDetails; briefId: number; briefUid: string }>()
const review = useReview(toRef(props, 'details'))
const action = useCampaignAction(toRef(props, 'briefId'))
const accepted = ref<string[]>([])
const router = useRouter()

const r = computed(() => review.data.value)
const ready = computed(() => !!r.value && r.value.warnings.every((w) => accepted.value.includes(w.id)))
const approved = computed(() => props.details.campaign.status !== 'draft') // approved, then sending at once

function approve(): void {
  if (!r.value || action.isPending.value) return // once (the server also answers a repeat as done)
  const id = props.details.campaign.id
  const version = r.value.message_version
  // Approved: the sending page takes over.
  action.mutate(() => api.approve(id, version, accepted.value), {
    onSuccess: () => router.push({ name: 'sending', params: { uid: props.briefUid } }),
  })
}
</script>

<template>
  <UCard>
    <template #header><span class="font-semibold">{{ approved ? 'Approved' : 'Review and approve' }}</span></template>
    <p v-if="approved" class="text-sm">
      v{{ details.campaign.message_version }} and its recipients are frozen; sending: {{ details.campaign.status }}.
    </p>
    <template v-else>
      <p v-if="review.isPending.value" class="text-sm text-muted">Counting the audience now…</p>
      <UAlert v-else-if="review.isError.value" color="error" variant="subtle" :title="errorText(review.error.value)" />
      <div v-else-if="r" class="flex flex-col gap-4">
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-sm">
          <div><div class="text-xs text-muted">Matching now</div><div class="text-lg font-semibold">{{ fmt(r.matching) }}</div></div>
          <div><div class="text-xs text-muted">SMS recipients</div><div class="text-lg font-semibold">{{ fmt(r.sms_recipients) }}</div></div>
          <div><div class="text-xs text-muted">Email recipients</div><div class="text-lg font-semibold">{{ fmt(r.email_recipients) }}</div></div>
          <div><div class="text-xs text-muted">Shortened names</div><div class="text-lg font-semibold">{{ fmt(r.shortened_names) }}</div></div>
        </div>
        <div v-if="r.warnings.length" class="flex flex-col gap-2">
          <span class="text-sm font-medium">Accept to approve</span>
          <UCheckbox v-for="w in r.warnings" :key="w.id" :label="w.text" color="warning"
            :model-value="accepted.includes(w.id)"
            @update:model-value="(v: boolean | 'indeterminate') => (accepted = v ? [...accepted, w.id] : accepted.filter((a) => a !== w.id))" />
        </div>
        <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
        <div>
          <UButton icon="i-lucide-badge-check" label="Approve" :disabled="!ready || action.isPending.value" :loading="action.isPending.value" @click="approve" />
        </div>
      </div>
    </template>
  </UCard>
</template>
