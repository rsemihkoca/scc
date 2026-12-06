<script setup lang="ts">
// The campaign of a brief whose audience is ready: write the messages (the AI streams them into
// the previews) and edit them, one row per channel: how it looks on the left, its text on the
// right. Every change is saved by itself a moment after typing stops. Next opens the review.
import { computed, nextTick, reactive, ref, toRef, watch, onBeforeUnmount, onMounted } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, type Alternatives, type CampaignDetails, type Message } from '@/api'
import { generate } from '@/generate'
import { length, variableLabel } from '@/message'
import { keys, useCampaign, useCampaignAction, type CampaignState } from '@/queries'
import TextEditor from '@/components/TextEditor.vue'
import Working from '@/components/Working.vue'
import Composer from '@/components/Composer.vue'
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

// The text being edited: the latest version, until the marketer changes it. Two marketers on the
// same campaign: a version someone else saved replaces the text here when nothing was typed since
// the version it started from; with typing not saved yet, it is a conflict, and the marketer picks
// (keep mine: saved as the next version, theirs stays in the history; or take theirs). Typing is
// never overwritten without asking.
const edit = reactive<Message>({ sms: '', email_subject: '', email_body: '' })
let sent: Message | undefined // what our save in flight sends
let base: Message | undefined // the version the text here started from
const conflict = ref(false)
// The server writes the SMS in standard SMS characters (ş → s, D28): texts are compared as it
// will store them, so our own save coming back folded is ours, not someone else's (evaluation 4).
const fold = (t: string) => {
  const f = details.value?.specs.find((x) => x.field === 'sms')?.fold ?? {}
  return [...t].map((c) => f[c] ?? c).join('')
}
const same = (a: Message, b: Message) =>
  fold(a.sms) === fold(b.sms) && a.email_subject === b.email_subject && a.email_body === b.email_body
watch(latest, (m) => {
  if (!m) return
  const ours = !!sent && same(m, sent) // our own save came back
  const untouched = !base || same(edit, base)
  if (ours && same(edit, sent!)) Object.assign(edit, m) // nothing typed since: show it as it is stored
  else if (!ours && untouched) Object.assign(edit, m) // theirs (or the first load), nothing typed here: shown
  else if (!ours && !same(edit, m)) conflict.value = true // theirs, and typing here not saved: ask
  base = { ...m }
  sent = undefined
}, { immediate: true })
function keepMine(): void { conflict.value = false; save() }
function takeTheirs(): void { if (latest.value) Object.assign(edit, latest.value); conflict.value = false }
const changed = computed(() => !!latest.value && !same(edit, latest.value))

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
  if (!c || approved.value || !changed.value || unsaved.value || conflict.value) return
  if (action.isPending.value) { timer = setTimeout(save, 400); return }
  sent = { ...edit }
  action.mutate(() => api.editMessages(c.campaign.id, c.campaign.message_version, { ...edit }))
}
watch(edit, () => { clearTimeout(timer); timer = setTimeout(save, 1000) })

// Saves now what is waiting for the debounce, and waits for it (at most 5 s): true when saved.
async function flush(): Promise<boolean> {
  clearTimeout(timer)
  for (let i = 0; i < 50 && (changed.value || action.isPending.value); i++) {
    if (!action.isPending.value) save()
    await new Promise((r) => setTimeout(r, 100))
  }
  return !changed.value
}
// Leaving the page (another step, another brief) saves what was typed; closing the tab with an
// edit not saved yet asks first.
onBeforeUnmount(() => { clearTimeout(timer); save() })
const warnOnClose = (e: BeforeUnloadEvent) => { if (changed.value) e.preventDefault() }
onMounted(() => window.addEventListener('beforeunload', warnOnClose))
onBeforeUnmount(() => window.removeEventListener('beforeunload', warnOnClose))
const saveState = computed(() => action.isPending.value ? 'Saving…' : changed.value ? 'Not saved yet' : 'Saved')

// Placeholders the text may use, inserted where the cursor is (the spec lists them; today only
// first_name everywhere, last_name and city in the email body; filled per person).
type Editor = { insert: (t: string) => void; replace: (r: { from: number; to: number }, t: string) => void }
const editors = reactive<Partial<Record<keyof Message, Editor>>>({})
// The variable last clicked (or right-clicked) in each text: the menu changes or removes that one.
const chip = reactive<Partial<Record<keyof Message, { from: number; to: number }>>>({})
const placeholderLabel = variableLabel

// Right-click in a text: insert a variable where the cursor is, or remove one the text uses.
const count = (f: keyof Message, ph: string) => [...edit[f].matchAll(new RegExp(`\\{\\{\\s*${ph}\\s*\\}\\}`, 'g'))].length
function removeVariable(f: keyof Message, ph: string): void {
  edit[f] = edit[f].replace(new RegExp(`\\s?\\{\\{\\s*${ph}\\s*\\}\\}`, 'g'), '')
}
const variables = (f: keyof Message) => (spec(f)?.placeholders ?? []).map((ph) => ({ id: ph, label: placeholderLabel[ph] ?? ph }))
const insertItems = (f: keyof Message) => variables(f).map((v) => ({ label: v.label, icon: 'i-lucide-braces', onSelect: () => insertInto(f, `{{${v.id}}}`) }))
// A channel's "Insert variable" goes into the text being edited (where its cursor is); when none of
// the channel's texts is being edited, into its main text (the SMS, the email's body).
const insertTarget = (fields: readonly (keyof Message)[]): keyof Message =>
  editing.value && fields.includes(editing.value) ? editing.value : fields[fields.length - 1]!
const variableItems = (fields: readonly (keyof Message)[]) => {
  const f = insertTarget(fields)
  return [[{ type: 'label' as const, label: `Into the ${({ sms: 'SMS', email_subject: 'subject', email_body: 'body' })[f]}` }, ...insertItems(f)]]
}

// Inserting into a text not being edited opens it first (at its end), then inserts.
async function insertInto(f: keyof Message, text: string): Promise<void> {
  if (editing.value !== f) { startEdit(f); await nextTick() }
  editors[f]?.insert(text)
}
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

// Options from the AI on the marketer's request: three per channel; select one per channel and
// Apply puts them in the editor (the autosave then makes them a version). Nothing changes before.
type Asking = { kind: 'idle' } | { kind: 'asking' } | { kind: 'shown'; alt: Alternatives } | { kind: 'failed'; error: string }
const asking = ref<Asking>({ kind: 'idle' })
const request = ref('')
async function ask(): Promise<void> {
  const c = details.value
  if (!c || asking.value.kind === 'asking') return // once
  // Options are written from the saved text: an edit not saved yet is saved first, and a text that
  // cannot be saved (empty, unknown variable) is fixed first, so Apply never wipes what was typed.
  if (unsaved.value) { asking.value = { kind: 'failed', error: `${unsaved.value}. Fix it first: the options are written from your text.` }; return }
  asking.value = { kind: 'asking' }
  if (!(await flush())) { asking.value = { kind: 'failed', error: 'Your last edit could not be saved yet; try again in a moment.' }; return }
  picked.sms = -1
  picked.email = -1
  try {
    asking.value = { kind: 'shown', alt: await api.options(c.campaign.id, request.value) }
    request.value = ''
  } catch (e) {
    asking.value = { kind: 'failed', error: errorText(e) }
  }
}
const picked = reactive<{ sms: number; email: number }>({ sms: -1, email: -1 })
// One-click asks; Suggest asks for fresh options.
const quick = [
  { label: 'Suggest', icon: 'i-lucide-lightbulb', request: '' },
  { label: 'Shorter', icon: 'i-lucide-scissors', request: 'Make them shorter.' },
  { label: 'More urgent', icon: 'i-lucide-timer', request: 'Make them more urgent.' },
  { label: 'Friendlier', icon: 'i-lucide-smile', request: 'Make them friendlier and warmer.' },
]
function askWith(r: string): void { request.value = r; ask() }
// A click selects (again: unselects); Apply puts the selected ones in the editor and closes.
function pickSMS(i: number): void { picked.sms = picked.sms === i ? -1 : i }
function pickEmail(i: number): void { picked.email = picked.email === i ? -1 : i }
function applyPicked(): void {
  if (asking.value.kind !== 'shown') return
  const alt = asking.value.alt
  const sms = alt.sms[picked.sms]
  const email = alt.emails[picked.email]
  if (sms) edit.sms = sms.text
  if (email) { edit.email_subject = email.subject; edit.email_body = email.body }
  closeOptions()
}
function closeOptions(): void { asking.value = { kind: 'idle' }; picked.sms = -1; picked.email = -1 }

// The one note above the card: why something is not saved or could not be written.
const notice = computed<string>(() => {
  if (writing.value.kind === 'failed') return writing.value.error
  if (asking.value.kind === 'failed') return asking.value.error
  if (unsaved.value) return unsaved.value
  if (action.isError.value) return errorText(action.error.value)
  return ''
})
// Preview mode, and one text at a time in edit mode (double-click it; Escape or clicking away ends).
const editing = ref<keyof Message | ''>('')
function startEdit(f: keyof Message): void {
  if (editing.value === f) return // already editing it: a double-click in the editor selects a word, as usual
  window.getSelection()?.removeAllRanges() // the double-click's own word selection
  if (!approved.value && latest.value && writing.value.kind !== 'writing') editing.value = f
}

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
  const text = edit[field].replace(/\{\{\s*[a-z_]+\s*\}\}/g, '')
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

// Notes come as a toast at the top centre, once each time they change (nothing in the page moves).
const toast = useToast()
const shownNotes = new Set<string>()
function note(text: string, actions?: { label: string; onClick: () => void }[]): void {
  if (!text || shownNotes.has(text)) return
  shownNotes.add(text)
  toast.add({ title: text, color: 'info', icon: 'i-lucide-info', actions: actions?.map((a) => ({ label: a.label, color: 'primary', variant: 'solid', size: 'xs', onClick: a.onClick })),
    'onUpdate:open': (open: boolean) => { if (!open) shownNotes.delete(text) } })
}
watch(notice, (n) => note(n))
watch(writing, (w) => { if (w.kind === 'writing' && w.notes.length) note(`The first draft went back to the AI: ${w.notes.join(' · ')}`) })
watch(problems, (ps) => ps.forEach((p) => note(p.message)))
watch(() => (['sms', 'email_subject', 'email_body'] as const).map((f) => unsupported(f).join(' ')), () => {
  for (const f of ['sms', 'email_subject', 'email_body'] as const) {
    const bad = unsupported(f)
    if (bad.length && !approved.value) note(`${bad.join(' ')} cannot be sent in one SMS`, fixable(f) ? [{ label: 'Fix', onClick: () => fix(f) }] : undefined)
  }
})

</script>

<template>
  <!-- The card, and under it the AI bar floating at the bottom of the screen. -->
  <div class="flex flex-col gap-3 min-h-[calc(100dvh-7.5rem)]">
  <UCard id="step-message" :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <span class="flex items-center gap-3">
          <span class="flex flex-col">
            <span class="font-semibold">Messages</span>
            <span v-if="latest && !approved" class="text-[11px] text-dimmed">Double-click a text to edit it · Done or Esc to finish</span>
          </span>
          <span v-if="details?.versions.length" class="text-xs text-muted">
            v{{ details.campaign.message_version }} · {{ details.versions.at(-1)?.source === 'ai' ? 'AI' : 'edited' }}
            <template v-if="!approved"> · {{ saveState }}</template>
          </span>
          <span v-if="conflict" class="flex items-center gap-2 rounded-md bg-warning/10 px-2 py-1 text-xs text-warning" role="alert">
            Someone else saved a newer version while you were editing.
            <UButton size="xs" variant="soft" color="warning" label="Keep mine" @click="keepMine" />
            <UButton size="xs" variant="ghost" color="neutral" label="Take theirs" @click="takeTheirs" />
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

      <!-- One channel after the other, each across the whole width: the message as people get it,
           then its text. Everything shows in full; nothing scrolls inside. -->
      <!-- Side by side: the SMS at a phone's width on the left, the email on the right, a line between. -->
      <div v-if="latest || writing.kind === 'writing'" class="grid gap-5 lg:grid-cols-[minmax(0,24rem)_auto_minmax(0,1fr)] items-stretch">
        <template v-for="(ch, ci) in channels" :key="ch.id">
          <div v-if="ci === 1" class="hidden lg:block w-px self-stretch bg-accented" aria-hidden="true" />
          <section class="flex flex-col gap-2 min-w-0">
            <!-- The channel's divider, with its "Insert variable" at the right end. -->
            <div class="flex items-center gap-3">
              <USeparator :icon="ch.icon" :label="ch.label" class="flex-1" />
              <!-- closing the menu leaves the focus in the editor (where the variable went), not on the button -->
              <UDropdownMenu v-if="latest && !approved" :items="variableItems(ch.fields)"
                :content="{ onCloseAutoFocus: (e: Event) => e.preventDefault() }">
                <UButton size="xs" variant="ghost" icon="i-lucide-braces" label="Insert variable" />
              </UDropdownMenu>
            </div>
            <!-- Per text: insert a variable, and how much of the limit it uses. -->
            <div v-if="latest && writing.kind !== 'writing'" class="flex flex-wrap items-center justify-end gap-x-4 gap-y-1 text-xs w-full"
              >
              <!-- While a text of this channel is edited: Done ends it (so does Escape). -->
              <UButton v-if="editing && ch.fields.includes(editing)" size="xs" color="primary" variant="solid" icon="i-lucide-check"
                label="Done" class="me-auto" @click="editing = ''" />
              <span v-for="f in ch.fields" :key="`t${f}`" class="flex items-center gap-2">
                <span class="text-muted">{{ labels[f] }}</span>
                <span :class="counter(f).over ? 'text-warning font-medium' : 'text-muted'" class="tabular-nums">
                  {{ counter(f).n }}<template v-if="counter(f).max">/{{ counter(f).max }}</template>
                </span>
              </span>
            </div>

            <!-- The message as people get it; a double-click on a text edits it right there. -->
            <SmsPreview v-if="ch.id === 'sms'" class="w-full flex-1" :text="shown.sms" :footer="spec('sms')?.footer ?? ''" :writing="writing.kind === 'writing'"
              @edit="startEdit('sms')">
              <template v-if="editing === 'sms'" #text>
                <UContextMenu :items="variableMenu('sms')">
                  <TextEditor :ref="(e) => { if (e) editors.sms = e as never }" v-model="edit.sms" bare autofocus :marks="marks"
                    @chip="(r) => (chip.sms = r)" @done="editing = ''" />
                </UContextMenu>
              </template>
            </SmsPreview>
            <EmailPreview v-else :subject="shown.email_subject" :body="shown.email_body"
              :footer="spec('email_body')?.footer ?? ''" :writing="writing.kind === 'writing'" @edit="startEdit">
              <template v-if="editing === 'email_subject'" #subject>
                <UContextMenu :items="variableMenu('email_subject')">
                  <TextEditor :ref="(e) => { if (e) editors.email_subject = e as never }" v-model="edit.email_subject" bare autofocus single-line
                    :marks="marks" @chip="(r) => (chip.email_subject = r)" @done="editing = ''" />
                </UContextMenu>
              </template>
              <template v-if="editing === 'email_body'" #body>
                <UContextMenu :items="variableMenu('email_body')">
                  <TextEditor :ref="(e) => { if (e) editors.email_body = e as never }" v-model="edit.email_body" bare autofocus :marks="marks"
                    @chip="(r) => (chip.email_body = r)" @done="editing = ''" />
                </UContextMenu>
              </template>
            </EmailPreview>
          </section>
        </template>
      </div>

    </div>
  </UCard>

  <!-- The AI bar: floating at the bottom, over the page. What the brief said about the message, quick
       asks, the options the AI wrote, and a box to ask in the marketer's own words. -->
  <div v-if="!approved" class="mt-auto sticky bottom-0 z-10 pb-1">
    <div class="rounded-3xl bg-elevated/90 backdrop-blur ring ring-default shadow-lg p-3 flex flex-col gap-2">
      <Transition name="fade">
        <section v-if="asking.kind === 'shown'" class="flex flex-col gap-3 max-h-[45dvh] overflow-auto">
          <div class="flex items-center justify-between">
            <span class="text-sm font-semibold">Options from the AI · select, then Apply</span>
            <UButton size="xs" icon="i-lucide-x" color="neutral" variant="ghost" aria-label="Close" @click="closeOptions" />
          </div>
          <div v-if="asking.alt.sms.length" class="grid gap-2 md:grid-cols-3">
            <button v-for="(o, i) in asking.alt.sms" :key="`s${i}`" type="button" :disabled="o.problems.length > 0"
              class="text-start text-sm rounded-md border px-3 py-2 transition-colors disabled:opacity-50"
              :class="picked.sms === i ? 'border-primary bg-primary/10' : 'border-default hover:border-primary/60'"
              @click="pickSMS(i)">
              <span class="flex items-center gap-1.5 text-xs text-muted mb-1"><UIcon name="i-lucide-message-square" class="size-3.5" />SMS {{ i + 1 }}</span>
              {{ o.text }}
              <span v-for="(p, pi) in o.problems" :key="pi" class="block text-xs text-warning mt-1">{{ p }}</span>
            </button>
          </div>
          <div v-if="asking.alt.emails.length" class="grid gap-2 md:grid-cols-3">
            <button v-for="(o, i) in asking.alt.emails" :key="`e${i}`" type="button" :disabled="o.problems.length > 0"
              class="text-start text-sm rounded-md border px-3 py-2 transition-colors disabled:opacity-50"
              :class="picked.email === i ? 'border-primary bg-primary/10' : 'border-default hover:border-primary/60'"
              @click="pickEmail(i)">
              <span class="flex items-center gap-1.5 text-xs text-muted mb-1"><UIcon name="i-lucide-mail" class="size-3.5" />Email {{ i + 1 }}</span>
              <span class="block font-medium text-highlighted">{{ o.subject }}</span>
              <span class="block text-muted line-clamp-3 whitespace-pre-wrap">{{ o.body }}</span>
              <span v-for="(p, pi) in o.problems" :key="pi" class="block text-xs text-warning mt-1">{{ p }}</span>
            </button>
          </div>
          <div class="flex items-center justify-end gap-2">
            <span class="me-auto text-xs text-muted">
              {{ picked.sms >= 0 ? `SMS ${picked.sms + 1}` : 'SMS unchanged' }} · {{ picked.email >= 0 ? `Email ${picked.email + 1}` : 'email unchanged' }}
            </span>
            <UButton size="sm" variant="ghost" color="neutral" label="Cancel" @click="closeOptions" />
            <UButton size="sm" color="primary" variant="solid" icon="i-lucide-check" label="Apply" :disabled="picked.sms < 0 && picked.email < 0" @click="applyPicked" />
          </div>
        </section>
      </Transition>
      <Working v-if="asking.kind === 'asking'" label="Writing options" />
      <Working v-else-if="writing.kind === 'writing'" :label="writing.draft.email_subject !== undefined ? 'Writing the email' : 'Writing the SMS'" />
      <div class="flex flex-wrap items-center gap-1.5">
        <UBadge v-for="(n, i) in notes" :key="`n${i}`" :label="n" variant="soft" color="neutral" icon="i-lucide-file-text" class="max-w-80 truncate" :title="`From the brief: ${n}`" />
        <span class="ms-auto" />
        <template v-if="writing.kind !== 'writing' && asking.kind !== 'asking'">
          <UButton v-if="!latest" size="xs" color="primary" variant="solid" icon="i-lucide-sparkles" label="Write the messages" @click="write" />
          <template v-else>
            <UButton v-for="q in quick" :key="q.label" size="xs" variant="soft" :icon="q.icon" :label="q.label" @click="askWith(q.request)" />
          </template>
        </template>
      </div>
      <Composer v-if="latest" v-model="request" :busy="asking.kind === 'asking'"
        placeholder="Ask the AI: a shorter SMS, another email subject, mention free delivery…" @submit="ask" />
    </div>
  </div>
  </div>
</template>
