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
import Working from '@/components/Working.vue'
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
// What keeps the text from being saved, found here before asking the server: an empty text or a
// placeholder that does not exist (half typed). Shown as a note above the card, never as an error.
const unsaved = computed<string>(() => {
  const empty = (Object.keys(labels) as (keyof Message)[]).filter((f) => edit[f].trim() === '')
  if (empty.length) return `${empty.map(fieldName).join(', ')} ${empty.length > 1 ? 'are' : 'is'} empty: not saved until written`
  for (const f of Object.keys(labels) as (keyof Message)[]) {
    const bad = [...edit[f].matchAll(/\{\{\s*([^{}]*?)\s*\}\}/g)].map((m) => m[1]!).find((n) => !(spec(f)?.placeholders ?? []).includes(n))
    if (bad !== undefined) return `${fieldName(f)} uses {{${bad}}}, which does not exist: not saved until fixed`
  }
  return ''
})
const fieldName = (f: keyof Message) => ({ sms: 'The SMS', email_subject: 'The email subject', email_body: 'The email body' })[f]

function save(): void {
  const c = details.value
  if (!c || approved.value || !changed.value || unsaved.value) return
  if (action.isPending.value) { timer = setTimeout(save, 400); return }
  sent = { ...edit }
  action.mutate(() => api.editMessages(c.campaign.id, c.campaign.message_version, { ...edit }))
}
watch(edit, () => { clearTimeout(timer); timer = setTimeout(save, 1000) })
const saveState = computed(() => action.isPending.value ? 'Saving…' : changed.value ? 'Not saved yet' : 'Saved')

// Placeholders the text may use, inserted where the cursor is (the spec lists them; today only
// first_name, filled per person and shortened if the SMS would not fit).
type Editor = { insert: (t: string) => void; replace: (r: { from: number; to: number }, t: string) => void }
const editors = reactive<Partial<Record<keyof Message, Editor>>>({})
// The variable last clicked (or right-clicked) in each text: the menu changes or removes that one.
const chip = reactive<Partial<Record<keyof Message, { from: number; to: number }>>>({})
const placeholderLabel: Record<string, string> = { first_name: 'First name' }

// Right-click in a text: insert a variable where the cursor is, or remove one the text uses.
const count = (f: keyof Message, ph: string) => [...edit[f].matchAll(new RegExp(`\\{\\{\\s*${ph}\\s*\\}\\}`, 'g'))].length
function removeVariable(f: keyof Message, ph: string): void {
  edit[f] = edit[f].replace(new RegExp(`\\s?\\{\\{\\s*${ph}\\s*\\}\\}`, 'g'), '')
}
const variables = (f: keyof Message) => (spec(f)?.placeholders ?? []).map((ph) => ({ id: ph, label: placeholderLabel[ph] ?? ph }))
const insertItems = (f: keyof Message) => variables(f).map((v) => ({ label: v.label, icon: 'i-lucide-braces', onSelect: () => editors[f]?.insert(`{{${v.id}}}`) }))
const variableMenu = (f: keyof Message) => {
  const at = chip[f]
  if (at) {
    return [
      variables(f).map((v) => ({ label: v.label, icon: 'i-lucide-braces', onSelect: () => editors[f]?.replace(at, `{{${v.id}}}`) })),
      [{ label: 'Remove this variable', icon: 'i-lucide-trash-2', color: 'error' as const, onSelect: () => editors[f]?.replace(at, '') }],
    ]
  }
  return variableMenuAll(f)
}
const variableMenuAll = (f: keyof Message) => [
  [{ label: 'Insert variable', icon: 'i-lucide-braces', children: insertItems(f) }],
  (spec(f)?.placeholders ?? []).filter((ph) => count(f, ph) > 0).map((ph) => ({
    label: `Remove ${placeholderLabel[ph] ?? ph} (${count(f, ph)})`, icon: 'i-lucide-trash-2', color: 'error' as const,
    onSelect: () => removeVariable(f, ph) })),
]

// The one note above the card: why something is not saved or could not be written.
const notice = computed<string>(() => {
  if (writing.value.kind === 'failed') return writing.value.error
  if (unsaved.value) return unsaved.value
  if (action.isError.value) return errorText(action.error.value)
  return ''
})
// Notes on one channel's texts, shown above its section: limits and what approval would refuse.
const sectionNotes = (fields: readonly (keyof Message)[]) => problems.value.filter((p) => fields.includes(p.field as keyof Message)).map((p) => p.message)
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
  <div class="flex flex-col gap-2">
  <!-- Room for one note above the card, so nothing jumps when one appears. -->
  <div class="min-h-9">
    <Transition name="fade">
      <UAlert v-if="notice" color="info" variant="subtle" icon="i-lucide-info" :title="notice" :ui="{ root: 'py-2' }" />
    </Transition>
  </div>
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
      <Working v-if="writing.kind === 'writing'" :label="writing.draft.email_subject !== undefined ? 'Writing the email' : 'Writing the SMS'" />
      <UAlert v-if="writing.kind === 'writing' && writing.notes.length" color="info" variant="subtle" icon="i-lucide-rotate-ccw"
        title="The first draft went back to the AI" :description="writing.notes.join(' · ')" />

      <!-- Two columns, SMS and email; in each the message as people get it on top, its text below. -->
      <div v-if="latest || writing.kind === 'writing'" class="grid gap-5 lg:grid-cols-[1fr_auto_1fr]">
        <template v-for="(ch, ci) in channels" :key="ch.id">
          <div v-if="ci === 1" class="hidden lg:block w-px self-stretch bg-accented" aria-hidden="true" />
          <section class="flex flex-col gap-2 min-w-0">
            <span class="flex items-center gap-2 text-sm font-semibold text-highlighted"><UIcon :name="ch.icon" class="size-4" />{{ ch.label }}</span>
            <UAlert v-for="(n, i) in sectionNotes(ch.fields)" :key="i" color="info" variant="subtle" icon="i-lucide-info" :title="n" :ui="{ root: 'py-1.5' }" />
            <SmsPreview v-if="ch.id === 'sms'" class="h-44" :text="shown.sms" :footer="spec('sms')?.footer ?? ''" :writing="writing.kind === 'writing'" />
            <EmailPreview v-else class="h-44" :subject="shown.email_subject" :body="shown.email_body"
              :footer="spec('email_body')?.footer ?? ''" :writing="writing.kind === 'writing'" />

            <template v-if="latest && writing.kind !== 'writing'">
              <div v-for="f in ch.fields" :key="f" class="flex flex-col gap-1">
                <UAlert v-if="unsupported(f).length && !approved" color="info" variant="subtle" icon="i-lucide-info" :ui="{ root: 'py-1.5' }"
                  :title="`${unsupported(f).join(' ')} cannot be sent in one SMS`">
                  <template v-if="fixable(f)" #actions>
                    <UButton size="xs" label="Fix" icon="i-lucide-wand-sparkles" @click="fix(f)" />
                  </template>
                </UAlert>
                <div class="flex items-center justify-between gap-2 text-xs">
                  <span class="font-medium text-highlighted">{{ labels[f] }}</span>
                  <span class="flex items-center gap-2">
                    <UDropdownMenu :items="insertItems(f)" :disabled="approved">
                      <UButton size="xs" icon="i-lucide-braces" label="Insert variable" :disabled="approved" />
                    </UDropdownMenu>
                    <span :class="counter(f).over ? 'text-warning font-medium' : 'text-muted'" class="tabular-nums">
                      {{ counter(f).n }}<template v-if="counter(f).max">/{{ counter(f).max }}</template>
                    </span>
                  </span>
                </div>
                <UContextMenu :items="variableMenu(f)" :disabled="approved">
                  <TextEditor :ref="(e) => { if (e) editors[f] = e as never }" v-model="edit[f]" :single-line="f === 'email_subject'" :marks="marks"
                    :disabled="approved" :class="f === 'email_body' ? 'max-h-32 overflow-auto' : f === 'sms' ? 'min-h-16' : ''"
                    @chip="(r) => (chip[f] = r)" />
                </UContextMenu>
              </div>
              <!-- What the law adds after the text: shown here, written by the system. -->
              <UInput :model-value="(spec(ch.id === 'sms' ? 'sms' : 'email_body')?.footer ?? '').trim().replace('{{unsubscribe_link}}', 'personal link')"
                readonly icon="i-lucide-lock" size="xs" variant="soft" class="w-full"
                :title="ch.id === 'sms' ? 'Opt-out line, required by law: added by the system, counted in the 160' : 'Unsubscribe line, required by law: added by the system'" />
            </template>
          </section>
        </template>
      </div>

      <!-- Last row: what the brief said about the message, and the AI's writing. -->
      <div class="flex items-center justify-between gap-4 pt-1">
        <p class="text-sm text-muted min-w-0 truncate" :title="notes.join(' · ')">
          <template v-if="notes.length"><span class="font-medium text-default">From the brief:</span> {{ notes.join(' · ') }}</template>
        </p>
        <template v-if="!approved && writing.kind !== 'writing'">
          <UButton v-if="!latest" icon="i-lucide-sparkles" label="Write with AI" class="shrink-0" :loading="state.isPending.value" @click="write" />
          <UButton v-else label="Write again with AI" variant="ghost" icon="i-lucide-sparkles" class="shrink-0"
            :disabled="changed || action.isPending.value" @click="write" />
        </template>
      </div>
    </div>
  </UCard>
  </div>
</template>
