<script setup lang="ts">
// The campaign of a brief whose audience is ready: write the messages (the AI streams them into
// the previews) and edit them. Review and approval are on the next page.
import { computed, reactive, ref, toRef, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, type CampaignDetails, type Message } from '@/api'
import { generate } from '@/generate'
import { length } from '@/message'
import { keys, useCampaign, useCampaignAction, type CampaignState } from '@/queries'
import TextEditor from '@/components/TextEditor.vue'
import AiOrb from '@/components/AiOrb.vue'
import SmsPreview from '@/components/SmsPreview.vue'
import EmailPreview from '@/components/EmailPreview.vue'

const props = defineProps<{ briefId: number; briefUid: string; notes: string[] }>() // notes: what the brief said about the message
const briefId = toRef(props, 'briefId')
const state = useCampaign(briefId)
const action = useCampaignAction(briefId)
const qc = useQueryClient()

const details = computed<CampaignDetails | undefined>(() => (state.data.value?.kind === 'some' ? state.data.value.value : undefined))
const latest = computed<Message | undefined>(() => details.value?.versions.at(-1)?.message)
const approved = computed(() => !!details.value && details.value.campaign.status !== 'draft')

// The text being edited: the latest version, until the marketer changes it.
const edit = reactive<Message>({ sms: '', email_subject: '', email_body: '' })
watch(latest, (m) => { if (m) Object.assign(edit, m) }, { immediate: true })
const changed = computed(() => !!latest.value && (edit.sms !== latest.value.sms ||
  edit.email_subject !== latest.value.email_subject || edit.email_body !== latest.value.email_body))

// Generation: what the model has written so far, shown in the previews as it arrives.
type Writing = { kind: 'idle' } | { kind: 'writing'; draft: Partial<Message>; notes: string[] } | { kind: 'failed'; error: string }
const writing = ref<Writing>({ kind: 'idle' })

async function write(): Promise<void> {
  if (writing.value.kind === 'writing') return // once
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
  if (!c || action.isPending.value) return // once
  action.mutate(() => api.editMessages(c.campaign.id, c.campaign.message_version, { ...edit }))
}

const spec = (field: string) => details.value?.specs.find((s) => s.field === field)
const counter = (field: keyof Message) => {
  const sp = spec(field)
  const max = sp?.max_chars ?? 0
  const twice = [...edit[field]].filter((ch) => sp?.counts_twice.includes(ch)).length // € in an SMS takes two
  const n = length(edit[field]) + twice + [...(sp?.footer ?? '')].length // the opt-out line counts too
  return { n, max, over: max > 0 && n > max }
}
const placeholderText = '{{first_name}}'

// Characters a field cannot carry (an SMS: outside the GSM alphabet), seen while typing. The server
// sends the alphabet and how to write each such character (Spec.fold): Fix applies it, one source.
const unsupported = (field: keyof Message): string[] => {
  const sp = spec(field)
  if (!sp?.alphabet) return []
  const text = edit[field].replace(/\{\{\s*first_name\s*\}\}/g, '')
  return [...new Set([...text].filter((ch) => !sp.alphabet.includes(ch)))]
}
const fixable = (field: keyof Message) => unsupported(field).every((ch) => ch in (spec(field)?.fold ?? {}))
function fix(field: keyof Message): void {
  const fold = spec(field)?.fold ?? {}
  edit[field] = [...edit[field]].map((ch) => fold[ch] ?? ch).join('')
}
const labels: Record<keyof Message, string> = { sms: 'SMS', email_subject: 'Email subject', email_body: 'Email body' }
// Ready for review: saved, written, and nothing the server would block.
const reviewable = computed(() => !!latest.value && !changed.value && !approved.value && problems.value.length === 0)
const problems = computed(() => details.value?.problems ?? [])
</script>

<template>
  <UCard id="step-message" :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="font-semibold">Messages</span>
        <UBadge v-if="approved" label="approved" color="success" variant="subtle" />
        <span v-else-if="details?.versions.length" class="text-xs text-muted">
          v{{ details.campaign.message_version }} · {{ details.versions.at(-1)?.source === 'ai' ? 'AI' : 'edited' }}
        </span>
      </div>
    </template>

    <div class="flex flex-col gap-5">
      <p v-if="notes.length" class="text-sm text-muted">
        <span class="font-medium text-default">From the brief:</span> {{ notes.join(' · ') }}
      </p>
      <div v-if="!latest && writing.kind !== 'writing'" class="flex flex-col items-start gap-2">
        <p class="text-sm text-muted">One SMS (≤160) and one email, editable before approval.</p>
        <UButton icon="i-lucide-sparkles" label="Write the messages" class="transition-transform active:scale-95" :loading="state.isPending.value" @click="write" />
      </div>

      <UAlert v-if="writing.kind === 'failed'" color="error" variant="subtle" :title="writing.error" />
      <Transition name="fade">
        <div v-if="writing.kind === 'writing'" class="flex items-center gap-3 text-sm text-highlighted">
          <AiOrb busy :size="32" /> Writing the SMS and the email…
        </div>
      </Transition>
      <UAlert v-if="writing.kind === 'writing' && writing.notes.length" color="warning" variant="subtle" icon="i-lucide-rotate-ccw"
        title="The first draft went back to the AI" :description="writing.notes.join(' · ')" />

      <!-- Side by side, one screen: how it looks on the left, the text to edit on the right. -->
      <div v-if="latest || writing.kind === 'writing'" class="grid gap-5 lg:grid-cols-2 items-start">
      <div class="grid gap-4 sm:grid-cols-[14rem_1fr] lg:grid-cols-1 xl:grid-cols-[14rem_1fr] items-start">
        <SmsPreview :text="shown.sms" :footer="spec('sms')?.footer ?? ''" :writing="writing.kind === 'writing'" />
        <EmailPreview :subject="shown.email_subject" :body="shown.email_body" :footer="spec('email_body')?.footer ?? ''" :writing="writing.kind === 'writing'" />
      </div>

      <Transition name="fade">
        <div v-if="latest && writing.kind !== 'writing'" class="flex flex-col gap-3">
          <div v-for="f in (['sms', 'email_subject', 'email_body'] as const)" :key="f" class="flex flex-col gap-1">
            <UAlert v-if="unsupported(f).length && !approved" color="info" variant="subtle" icon="i-lucide-info" class="mb-1"
              :title="`${labels[f]}: ${unsupported(f).join(' ')} cannot be sent in one SMS`"
              :description="fixable(f) ? 'Fix writes them as standard letters (ş→s, ı→i, ç→c), as every SMS goes out (D28).' : 'Remove them: they have no standard SMS form.'">
              <template v-if="fixable(f)" #actions>
                <UButton size="xs" label="Fix" icon="i-lucide-wand-sparkles" @click="fix(f)" />
              </template>
            </UAlert>
            <div class="flex justify-between text-xs">
              <span class="font-medium text-highlighted">{{ labels[f] }}</span>
              <span :class="counter(f).over ? 'text-warning font-medium' : 'text-muted'">
                {{ counter(f).n }}<template v-if="counter(f).max">/{{ counter(f).max }}</template>
              </span>
            </div>
            <TextEditor v-model="edit[f]" :single-line="f === 'email_subject'" :disabled="approved"
              :class="{ 'max-h-56 overflow-auto': f === 'email_body' }" />
          </div>
          <p class="text-xs text-muted">· space · ¶ new line · <code v-text="placeholderText" /> filled per person, shortened if needed · the opt-out line is added by law and counted</p>
          <UAlert v-for="(p, i) in problems" :key="i" :color="p.kind === 'too_long' ? 'warning' : 'error'" variant="subtle" :title="p.message" />
          <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
          <div v-if="!approved" class="flex flex-wrap gap-2">
            <UButton label="Save changes" :disabled="!changed" :loading="action.isPending.value" @click="save" />
            <UButton label="Write again" variant="outline" icon="i-lucide-sparkles" :disabled="changed || action.isPending.value" @click="write" />
            <UButton v-if="reviewable" class="ms-auto" :to="{ name: 'approve', params: { uid: briefUid } }"
              label="Review and approve" trailing-icon="i-lucide-arrow-right" />
          </div>
          <div v-else class="flex justify-end">
            <UButton :to="{ name: 'sending', params: { uid: briefUid } }" :label="`Sending: ${details?.campaign.status}`" trailing-icon="i-lucide-arrow-right" />
          </div>
        </div>
      </Transition>
      </div>
    </div>
  </UCard>

</template>
