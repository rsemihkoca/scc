<script setup lang="ts">
// The campaign of a brief whose audience is ready: write the messages (the AI streams them into
// the previews), edit them, review what approval would freeze, approve.
import { computed, reactive, ref, toRef, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, type CampaignDetails, type Message } from '@/api'
import { generate } from '@/generate'
import { length, sampleName } from '@/message'
import { keys, useCampaign, useCampaignAction, type CampaignState } from '@/queries'
import TextEditor from '@/components/TextEditor.vue'
import SmsPreview from '@/components/SmsPreview.vue'
import EmailPreview from '@/components/EmailPreview.vue'
import ReviewPanel from '@/components/ReviewPanel.vue'

const props = defineProps<{ briefId: number }>()
const briefId = toRef(props, 'briefId')
const state = useCampaign(briefId)
const action = useCampaignAction(briefId)
const qc = useQueryClient()

const details = computed<CampaignDetails | undefined>(() => (state.data.value?.kind === 'some' ? state.data.value.value : undefined))
const latest = computed<Message | undefined>(() => details.value?.versions.at(-1)?.message)
const approved = computed(() => details.value?.campaign.status === 'approved')

// The text being edited: the latest version, until the marketer changes it.
const edit = reactive<Message>({ sms: '', email_subject: '', email_body: '' })
watch(latest, (m) => { if (m) Object.assign(edit, m) }, { immediate: true })
const changed = computed(() => !!latest.value && (edit.sms !== latest.value.sms ||
  edit.email_subject !== latest.value.email_subject || edit.email_body !== latest.value.email_body))

// Generation: what the model has written so far, shown in the previews as it arrives.
type Writing = { kind: 'idle' } | { kind: 'writing'; draft: Partial<Message>; notes: string[] } | { kind: 'failed'; error: string }
const writing = ref<Writing>({ kind: 'idle' })

async function write(): Promise<void> {
  writing.value = { kind: 'writing', draft: {}, notes: [] }
  try {
    const c = details.value ?? (await api.createCampaign(props.briefId))
    const done = await generate(c.campaign.id, {
      draft: (d) => { if (writing.value.kind === 'writing') writing.value.draft = d },
      retry: (p) => { writing.value = { kind: 'writing', draft: {}, notes: p } },
    })
    const next: CampaignState = { kind: 'some', value: done }
    qc.setQueryData(keys.campaign(props.briefId), next)
    writing.value = { kind: 'idle' }
  } catch (e) {
    writing.value = { kind: 'failed', error: errorText(e) }
  }
}

const shown = computed<Message>(() => {
  if (writing.value.kind === 'writing') {
    const d = writing.value.draft
    return { sms: d.sms ?? '', email_subject: d.email_subject ?? '', email_body: d.email_body ?? '' }
  }
  return edit
})

function save(): void {
  const c = details.value
  if (!c) return
  action.mutate(() => api.editMessages(c.campaign.id, c.campaign.message_version, { ...edit }))
}

const spec = (field: string) => details.value?.specs.find((s) => s.field === field)
const counter = (field: keyof Message) => {
  const max = spec(field)?.max_chars ?? 0
  const n = length(edit[field])
  return { n, max, over: max > 0 && n > max }
}
const placeholderText = '{{first_name}}'
const problems = computed(() => details.value?.problems ?? [])
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="font-semibold">Messages</span>
        <UBadge v-if="approved" label="approved" color="success" variant="subtle" />
        <span v-else-if="details?.versions.length" class="text-xs text-muted">
          version {{ details.campaign.message_version }} · {{ details.versions.at(-1)?.source === 'ai' ? 'written by the AI' : 'edited' }}
        </span>
      </div>
    </template>

    <div class="flex flex-col gap-5">
      <div v-if="!latest && writing.kind !== 'writing'" class="flex flex-col items-start gap-2">
        <p class="text-sm text-muted">The AI writes one SMS (at most 160 characters) and one email for this audience. You can edit both before approving.</p>
        <UButton icon="i-lucide-sparkles" label="Write the messages" :loading="state.isPending.value" @click="write" />
      </div>

      <UAlert v-if="writing.kind === 'failed'" color="error" variant="subtle" :title="writing.error" />
      <UAlert v-if="writing.kind === 'writing' && writing.notes.length" color="warning" variant="subtle" icon="i-lucide-rotate-ccw"
        title="The first draft went back to the AI" :description="writing.notes.join(' · ')" />

      <div v-if="latest || writing.kind === 'writing'" class="grid gap-6 md:grid-cols-[16rem_1fr] items-start">
        <SmsPreview :text="shown.sms" :writing="writing.kind === 'writing'" />
        <EmailPreview :subject="shown.email_subject" :body="shown.email_body" :writing="writing.kind === 'writing'" />
      </div>

      <template v-if="latest && writing.kind !== 'writing'">
        <USeparator label="Edit" />
        <div class="flex flex-col gap-4">
          <div v-for="f in (['sms', 'email_subject', 'email_body'] as const)" :key="f" class="flex flex-col gap-1">
            <div class="flex justify-between text-xs">
              <span class="font-medium text-highlighted">{{ { sms: 'SMS', email_subject: 'Email subject', email_body: 'Email body' }[f] }}</span>
              <span :class="counter(f).over ? 'text-warning font-medium' : 'text-muted'">
                {{ counter(f).n }}<template v-if="counter(f).max"> / {{ counter(f).max }}</template> characters with “{{ sampleName }}”
              </span>
            </div>
            <TextEditor v-model="edit[f]" :single-line="f === 'email_subject'" :disabled="approved" />
          </div>
          <p class="text-xs text-muted">· is a space, ¶ a new line. <code v-text="placeholderText" /> is filled per person; a name that does not fit 160 is shortened (first name, then initial).</p>
          <UAlert v-for="(p, i) in problems" :key="i" :color="p.kind === 'too_long' ? 'warning' : 'error'" variant="subtle" :title="p.message" />
          <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
          <div v-if="!approved" class="flex gap-2">
            <UButton label="Save changes" :disabled="!changed" :loading="action.isPending.value" @click="save" />
            <UButton label="Write again with AI" variant="outline" icon="i-lucide-sparkles" :disabled="changed" @click="write" />
          </div>
        </div>
      </template>
    </div>
  </UCard>

  <ReviewPanel v-if="details && latest && writing.kind !== 'writing' && !changed" :details="details" :brief-id="briefId" />
</template>
