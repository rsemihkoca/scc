<script setup lang="ts">
// Before approval, every step in one look: what the brief asked, who it reaches now (counted again,
// D19), the messages as people get them, and how sending will go; then the warnings to accept and
// one Approve, which freezes the messages and the recipients (D17) and opens the live sending.
import { computed, ref, toRef, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useRouter } from 'vue-router'
import { api, errorText, fmt, type BriefView, type CampaignDetails } from '@/api'
import { briefParts } from '@/brief'
import { keys, useCampaignAction, useReview } from '@/queries'
import SmsPreview from '@/components/SmsPreview.vue'
import EmailPreview from '@/components/EmailPreview.vue'
import Working from '@/components/Working.vue'

const props = defineProps<{ details: CampaignDetails; view: BriefView }>()
const review = useReview(toRef(props, 'details'))
const action = useCampaignAction(computed(() => props.view.brief.id))
const router = useRouter()
const qc = useQueryClient()
const accepted = ref<string[]>([])

const r = computed(() => review.data.value)
// The review must be of the messages on this screen: another tab may have saved a newer version.
// Then this page reloads them (and the review of them) instead of approving text nobody here saw.
const shownVersion = computed(() => props.details.campaign.message_version)
const stale = computed(() => !!r.value && r.value.message_version !== shownVersion.value)
watch(stale, (s) => {
  if (!s) return
  accepted.value = []
  qc.invalidateQueries({ queryKey: keys.campaign(props.view.brief.id) })
})
const ready = computed(() => !!r.value && !stale.value && r.value.warnings.every((w) => accepted.value.includes(w.id)))
const approved = computed(() => props.details.campaign.status !== 'draft') // approved, then sending at once
const parts = computed(() => briefParts(props.view.brief.text))
const audience = computed(() => (props.view.plan.outcome.status === 'ready' ? props.view.plan.outcome.audience : undefined))
const message = computed(() => props.details.versions.at(-1)?.message)
const spec = (field: string) => props.details.specs.find((s) => s.field === field)

// How long sending takes at the per-channel pace (95 a second; both channels run side by side).
const minutes = computed(() => {
  if (!r.value) return 0
  return Math.max(1, Math.ceil(Math.max(r.value.sms_recipients, r.value.email_recipients) / 95 / 60))
})

function approve(): void {
  if (!r.value || action.isPending.value) return // once (the server also answers a repeat as done)
  const id = props.details.campaign.id
  if (stale.value) return
  const version = shownVersion.value // the version shown here, and reviewed (stale is false)
  // Approved: the sending page takes over.
  action.mutate(() => api.approve(id, version, accepted.value), {
    onSuccess: () => router.push({ name: 'sending', params: { uid: props.view.brief.uid } }),
  })
}
</script>

<template>
  <UCard :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="font-semibold">{{ approved ? 'Approved' : 'Review and approve' }}</span>
        <UButton v-if="!approved" icon="i-lucide-badge-check" label="Approve" size="sm" :disabled="!ready || action.isPending.value"
          :loading="action.isPending.value" @click="approve" />
        <UButton v-else :to="{ name: 'sending', params: { uid: view.brief.uid } }" label="Sending" trailing-icon="i-lucide-arrow-right" size="sm" />
      </div>
    </template>

    <Working v-if="review.isPending.value && !approved" label="Counting the audience again" />
    <UAlert v-else-if="review.isError.value" color="error" variant="subtle" :title="errorText(review.error.value)" />

    <div v-else class="flex flex-col gap-4">
      <!-- 1 Brief · 2 Audience -->
      <div class="grid gap-4 lg:grid-cols-2">
        <section class="flex flex-col gap-2">
          <h3 class="flex items-center gap-2 text-xs font-semibold text-muted uppercase tracking-wide">
            <UIcon name="i-lucide-pencil-line" class="size-3.5" />Brief
          </h3>
          <p class="text-sm text-highlighted line-clamp-2">{{ parts.said }}</p>
          <p v-for="(c, i) in parts.clarified" :key="i" class="text-xs text-muted truncate">✓ {{ c.question }} → <span class="text-default">{{ c.answer }}</span></p>
          <div v-if="audience" class="flex flex-wrap gap-x-4 gap-y-1 text-xs">
            <span v-for="(c, i) in audience.conditions" :key="i" class="flex items-center gap-1.5">
              <UBadge v-if="audience.kinds?.[i]" :label="audience.kinds[i]" variant="soft" color="neutral" size="sm" />{{ c }}
            </span>
          </div>
        </section>
        <section class="flex flex-col gap-2">
          <h3 class="flex items-center gap-2 text-xs font-semibold text-muted uppercase tracking-wide">
            <UIcon name="i-lucide-users" class="size-3.5" />Audience, counted now
          </h3>
          <div v-if="r" class="grid grid-cols-3 gap-2">
            <div class="rounded-md bg-elevated/60 px-3 py-2">
              <div class="text-xs text-muted">Matching</div>
              <div class="text-xl font-bold tabular-nums">{{ fmt(r.matching) }}</div>
              <div v-if="r.planned !== r.matching" class="text-[11px] text-warning">was {{ fmt(r.planned) }}</div>
            </div>
            <div class="rounded-md bg-elevated/60 px-3 py-2">
              <div class="flex items-center gap-1 text-xs text-muted"><UIcon name="i-lucide-message-square" class="size-3.5" />SMS</div>
              <div class="text-xl font-bold tabular-nums">{{ r.sms_recipients ? fmt(r.sms_recipients) : '—' }}</div>
            </div>
            <div class="rounded-md bg-elevated/60 px-3 py-2">
              <div class="flex items-center gap-1 text-xs text-muted"><UIcon name="i-lucide-mail" class="size-3.5" />Email</div>
              <div class="text-xl font-bold tabular-nums">{{ r.email_recipients ? fmt(r.email_recipients) : '—' }}</div>
            </div>
          </div>
        </section>
      </div>

      <USeparator />

      <!-- 3 Messages, as people get them -->
      <section v-if="message" class="flex flex-col gap-2">
        <h3 class="flex items-center gap-2 text-xs font-semibold text-muted uppercase tracking-wide">
          <UIcon name="i-lucide-message-square-text" class="size-3.5" />Messages · v{{ details.campaign.message_version }}
        </h3>
        <div class="grid gap-4 md:grid-cols-[16rem_1fr]">
          <SmsPreview class="h-56" :text="message.sms" :footer="spec('sms')?.footer ?? ''" :class="{ 'opacity-40': r && !r.sms_recipients }" />
          <EmailPreview class="h-56" :subject="message.email_subject" :body="message.email_body" :footer="spec('email_body')?.footer ?? ''"
            :class="{ 'opacity-40': r && !r.email_recipients }" />
        </div>
      </section>

      <USeparator />

      <!-- 4 How sending goes -->
      <section class="flex flex-col gap-2">
        <h3 class="flex items-center gap-2 text-xs font-semibold text-muted uppercase tracking-wide">
          <UIcon name="i-lucide-send" class="size-3.5" />Sending
        </h3>
        <ul class="grid gap-x-6 gap-y-1 sm:grid-cols-2 text-sm">
          <li class="flex items-center gap-2"><UIcon name="i-lucide-gauge" class="size-4 text-primary" />Up to 95 a second per channel · about {{ minutes }} min</li>
          <li class="flex items-center gap-2"><UIcon name="i-lucide-shield-check" class="size-4 text-primary" />Consent checked again right before each send</li>
          <li class="flex items-center gap-2"><UIcon name="i-lucide-repeat" class="size-4 text-primary" />Retried when the provider fails or is busy, never sent twice</li>
          <li class="flex items-center gap-2"><UIcon name="i-lucide-scale" class="size-4 text-primary" />Opt-out line and unsubscribe link added by law</li>
        </ul>
      </section>

      <!-- What the marketer must accept -->
      <section v-if="r && r.warnings.length && !approved" class="flex flex-col gap-2 rounded-md border border-warning/40 bg-warning/5 p-3">
        <span class="text-sm font-medium">Accept to approve</span>
        <UCheckbox v-for="w in r.warnings" :key="w.id" :label="w.text" color="warning"
          :model-value="accepted.includes(w.id)"
          @update:model-value="(v: boolean | 'indeterminate') => (accepted = v ? [...accepted, w.id] : accepted.filter((a) => a !== w.id))" />
      </section>
      <p v-if="approved" class="text-sm text-muted">v{{ details.campaign.message_version }} and its recipients are frozen; sending: {{ details.campaign.status }}.</p>
      <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
    </div>
  </UCard>
</template>
