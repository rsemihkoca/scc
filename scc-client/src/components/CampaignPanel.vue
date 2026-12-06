<script setup lang="ts">
// The campaign of a brief whose audience is ready: write the messages (the AI streams them into
// the previews) and edit them, one row per channel: how it looks on the left, its text on the
// right. Every change is saved by itself a moment after typing stops. Next opens the review.
import { computed, reactive, ref, toRef, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, type CampaignDetails, type Message } from '@/api'
import { generate } from '@/generate'
import { length } from '@/message'
import { keys, useCampaign, useCampaignAction, type CampaignState } from '@/queries'
import TextEditor from '@/components/TextEditor.vue'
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

// The text being edited: the latest version, until the marketer changes it. A saved version
// replaces the text only if nothing was typed since it was sent (typing is never overwritten).
const edit = reactive<Message>({ sms: '', email_subject: '', email_body: '' })
let sent: Message | undefined
const same = (a: Message, b: Message) => a.sms === b.sms && a.email_subject === b.email_subject && a.email_body === b.email_body
watch(latest, (m) => {
  if (m && (!sent || same(edit, sent))) Object.assign(edit, m)
  sent = undefined
}, { immediate: true })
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

// Autosave: a second after the last keystroke, one save at a time; a save that the server refuses
// (an unknown placeholder half typed) is shown and the next keystroke tries again.
let timer: ReturnType<typeof setTimeout> | undefined
function save(): void {
  const c = details.value
  if (!c || approved.value || !changed.value) return
  if (action.isPending.value) { timer = setTimeout(save, 400); return }
  sent = { ...edit }
  action.mutate(() => api.editMessages(c.campaign.id, c.campaign.message_version, { ...edit }))
}
watch(edit, () => { clearTimeout(timer); timer = setTimeout(save, 1000) })
const saveState = computed(() => action.isPending.value ? 'Saving…' : changed.value ? 'Not saved yet' : 'Saved')

// Placeholders the text may use, inserted where the cursor is (the spec lists them; today only
// first_name, filled per person and shortened if the SMS would not fit).
const editors = reactive<Partial<Record<keyof Message, { insert: (t: string) => void }>>>({})
const placeholderLabel: Record<string, string> = { first_name: 'First name' }
// Spaces and line ends shown in the editors: on by default, one switch for all.
const marks = ref(true)

const spec = (field: string) => details.value?.specs.find((s) => s.field === field)
const counter = (field: keyof Message) => {
  const sp = spec(field)
  const max = sp?.max_chars ?? 0
  const twice = [...edit[field]].filter((ch) => sp?.counts_twice.includes(ch)).length // € in an SMS takes two
  const n = length(edit[field]) + twice + [...(sp?.footer ?? '')].length // the opt-out line counts too
  return { n, max, over: max > 0 && n > max }
}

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
const labels: Record<keyof Message, string> = { sms: 'Text', email_subject: 'Subject', email_body: 'Body' }
const channels = [
  { id: 'sms', label: 'SMS', icon: 'i-lucide-message-square', fields: ['sms'] as (keyof Message)[] },
  { id: 'email', label: 'Email', icon: 'i-lucide-mail', fields: ['email_subject', 'email_body'] as (keyof Message)[] },
] as const
// Ready for review: saved, written, and nothing the server would block.
const reviewable = computed(() => !!latest.value && !changed.value && !action.isPending.value && !approved.value && problems.value.length === 0)
const problems = computed(() => details.value?.problems ?? [])
</script>

<template>
  <UCard id="step-message" :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="flex items-center gap-3">
          <span class="font-semibold">Messages</span>
          <span v-if="details?.versions.length" class="text-xs text-muted">
            v{{ details.campaign.message_version }} · {{ details.versions.at(-1)?.source === 'ai' ? 'AI' : 'edited' }}
            <template v-if="!approved"> · {{ saveState }}</template>
          </span>
        </span>
        <span class="flex items-center gap-3">
        <USwitch v-if="latest" v-model="marks" size="xs" label="· ¶" :ui="{ label: 'text-xs text-muted' }"
          aria-label="Show spaces and line ends" />
        <UBadge v-if="approved" label="approved" color="primary" variant="subtle" />
        <UButton v-else :to="{ name: 'approve', params: { uid: briefUid } }" :disabled="!reviewable" label="Next"
          trailing-icon="i-lucide-arrow-right" size="sm" />
        </span>
      </div>
    </template>

    <div class="flex flex-col gap-4">
      <p v-if="notes.length" class="text-sm text-muted">
        <span class="font-medium text-default">From the brief:</span> {{ notes.join(' · ') }}
      </p>
      <div v-if="!latest && writing.kind !== 'writing'" class="flex flex-col items-start gap-2">
        <p class="text-sm text-muted">One SMS (≤160) and one email, editable before approval.</p>
        <UButton icon="i-lucide-sparkles" label="Write the messages" :loading="state.isPending.value" @click="write" />
      </div>

      <UAlert v-if="writing.kind === 'failed'" color="error" variant="subtle" :title="writing.error" />
      <div v-if="writing.kind === 'writing'" class="flex items-center gap-2 text-sm text-highlighted">
        <UIcon name="i-lucide-loader-circle" class="size-4 text-primary animate-spin" /> Writing the SMS and the email…
      </div>
      <UAlert v-if="writing.kind === 'writing' && writing.notes.length" color="warning" variant="subtle" icon="i-lucide-rotate-ccw"
        title="The first draft went back to the AI" :description="writing.notes.join(' · ')" />

      <template v-if="latest || writing.kind === 'writing'">
        <section v-for="ch in channels" :key="ch.id" class="flex flex-col gap-4">
          <USeparator :icon="ch.icon" :label="ch.label" />
          <div class="grid gap-5 lg:grid-cols-[22rem_1fr] items-start">
            <SmsPreview v-if="ch.id === 'sms'" class="h-72" :text="shown.sms" :footer="spec('sms')?.footer ?? ''" :writing="writing.kind === 'writing'" />
            <EmailPreview v-else class="h-72" :subject="shown.email_subject" :body="shown.email_body"
              :footer="spec('email_body')?.footer ?? ''" :writing="writing.kind === 'writing'" />

            <div v-if="latest && writing.kind !== 'writing'" class="flex flex-col gap-3">
              <div v-for="f in ch.fields" :key="f" class="flex flex-col gap-1">
                <UAlert v-if="unsupported(f).length && !approved" color="info" variant="subtle" icon="i-lucide-info" class="mb-1"
                  :title="`${unsupported(f).join(' ')} cannot be sent in one SMS`"
                  :description="fixable(f) ? 'Fix writes them as standard letters (ş→s, ı→i, ç→c), as every SMS goes out.' : 'Remove them: they have no standard SMS form.'">
                  <template v-if="fixable(f)" #actions>
                    <UButton size="xs" label="Fix" icon="i-lucide-wand-sparkles" @click="fix(f)" />
                  </template>
                </UAlert>
                <div class="flex items-center justify-between gap-2 text-xs">
                  <span class="font-medium text-highlighted">{{ labels[f] }}</span>
                  <span class="flex items-center gap-2">
                    <UTooltip v-for="ph in spec(f)?.placeholders ?? []" :key="ph"
                      :text="`Insert {{${ph}}}: filled per person${f === 'sms' ? ', shortened if the SMS would not fit' : ''}`">
                      <UButton size="xs" variant="soft" icon="i-lucide-plus" :label="placeholderLabel[ph] ?? ph" :disabled="approved"
                        @click="editors[f]?.insert(`{{${ph}}}`)" />
                    </UTooltip>
                    <span :class="counter(f).over ? 'text-warning font-medium' : 'text-muted'" class="tabular-nums">
                      {{ counter(f).n }}<template v-if="counter(f).max">/{{ counter(f).max }}</template>
                    </span>
                  </span>
                </div>
                <TextEditor :ref="(e) => { if (e) editors[f] = e as never }" v-model="edit[f]" :single-line="f === 'email_subject'" :marks="marks"
                  :disabled="approved" :class="{ 'max-h-44 overflow-auto': f === 'email_body' }" />
              </div>
              <template v-for="(p, i) in problems" :key="i">
                <UAlert v-if="ch.fields.includes(p.field)" :color="p.kind === 'too_long' ? 'warning' : 'error'" variant="subtle" :title="p.message" />
              </template>
            </div>
          </div>
        </section>
        <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
        <div v-if="latest && !approved && writing.kind !== 'writing'">
          <UButton label="Write again" variant="ghost" icon="i-lucide-sparkles" :disabled="changed || action.isPending.value" @click="write" />
        </div>
      </template>
    </div>
  </UCard>
</template>
