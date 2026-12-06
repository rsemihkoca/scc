<script setup lang="ts">
import { computed } from 'vue'
import { api, errorText, type AnswerInput, type BriefView } from '@/api'
import { useBriefAction } from '@/queries'
import Questions from '@/components/Questions.vue'
import AudiencePanel from '@/components/AudiencePanel.vue'
import FlowPage from '@/components/FlowPage.vue'
import { useLibrary } from '@/library'
import { briefParts, diffWords, versionText, type Piece } from '@/brief'
import PlanningProgress from '@/components/PlanningProgress.vue'

const props = defineProps<{ view: BriefView }>()
const result = computed(() => props.view.plan.outcome)
const action = useBriefAction() // answer, retry, undo
const { copyId } = useLibrary()
const parts = computed(() => briefParts(props.view.brief.text))
// Version i as it reads, with what changed since the version before it marked (the first: none).
const changes = (i: number): Piece[] => {
  const vs = props.view.versions
  const now = versionText(vs[i]!)
  return i === 0 ? [{ text: now, added: false }] : diffWords(versionText(vs[i - 1]!), now)
}
// The questions the marked words answer (on hover).
// The brief card: the current text, the words put in marked; what was taken out is left out (with
// the space it leaves), it shows in the versions.
const current = computed<Piece[]>(() => changes(props.view.versions.length - 1).filter((x) => !x.removed)
  .reduce<Piece[]>((acc, p) => {
    const prev = acc.at(-1)?.text ?? ''
    if (/\s$/.test(prev) && /^\s/.test(p.text)) p = { ...p, text: p.text.replace(/^\s+/, '') }
    if (p.text !== '') acc.push(p)
    return acc
  }, []))

// The brief as it stands, to copy (into the Brief step, a new brief, anywhere).
const currentText = computed(() => versionText(props.view.versions.at(-1)!))
const toast = useToast()
async function copyText(text: string): Promise<void> {
  await navigator.clipboard.writeText(text)
  toast.add({ title: 'Brief copied', icon: 'i-lucide-copy', color: 'success' })
}
const answeredBy = computed(() => parts.value.clarified.map((c) => c.question).join(' · '))
// Which channels the counted people must consent to.
const consent = computed(() => {
  if (result.value.status !== 'ready') return ''
  const ch = result.value.audience.channels
  return ch.length === 1 ? (ch[0] === 'sms' ? 'SMS' : 'email') : 'SMS or email'
})
const busy = computed(() => action.isPending.value)

// Filters that could not be applied are shown at the top: the count below does not include them.
const unmapped = computed(() => ('feedback' in result.value ? result.value.feedback.unmapped : []))

const when = (iso: string): string =>
  new Date(iso).toLocaleString('en-GB', { timeZone: 'Europe/Istanbul', dateStyle: 'medium', timeStyle: 'short' })

const id = () => props.view.brief.id
// Every action runs once at a time: a second click while one is on its way does nothing.
const once = (f: () => Promise<BriefView>) => { if (!action.isPending.value) action.mutate(f) }
const answer = (answers: AnswerInput[]) => once(() => api.answer(id(), props.view.plan.id, answers))
const replan = () => once(() => api.replan(id()))
const undo = () => once(() => api.undo(id(), props.view.plan.id))
</script>

<template>
  <FlowPage :view="view">

    <!-- The brief: what was asked and, once planned, exactly who is counted (written by code from
         the rule, D22). Next opens the message. -->
    <UCard :ui="{ header: 'px-4 py-2.5', body: 'p-4' }">
      <template #header>
        <div class="flex items-center justify-between gap-3">
          <span class="font-semibold">Brief</span>
          <span class="flex items-center gap-2">
          <UButton v-if="result.status === 'ready'" :to="{ name: 'message', params: { uid: view.brief.uid } }" label="Next"
            trailing-icon="i-lucide-arrow-right" size="sm" />
          </span>
        </div>
      </template>
      <!-- The brief as it stands now: the marketer's words, and what clarification added in purple
           (the question it answered on hover). -->
      <div class="flex items-start gap-2">
        <p class="whitespace-pre-wrap flex-1"><template v-for="(p, i) in current" :key="i"><span
        :class="{ 'text-primary font-semibold': p.added }" :title="p.added ? answeredBy : undefined">{{ p.text }}</span></template></p>
        <UTooltip text="Copy the brief as it stands">
          <UButton icon="i-lucide-copy" size="xs" variant="ghost" color="neutral" aria-label="Copy the brief" @click="copyText(currentText)" />
        </UTooltip>
      </div>
      <p class="flex items-center gap-1.5 text-xs text-muted mt-2 min-w-0">
        <UTooltip :text="`Copy the brief id · v${view.brief.version} · ${view.plan.model} · counts as of ${when(view.plan.reference_at)}`">
          <button type="button" class="flex items-center gap-1 font-mono hover:text-primary transition-colors shrink-0" @click="copyId(view.brief.uid)">
            {{ view.brief.uid }}<UIcon name="i-lucide-copy" class="size-3" />
          </button>
        </UTooltip>
      </p>
      <Transition name="fade">
      <div v-if="result.status === 'ready'">
        <USeparator class="my-3" />
        <ul class="flex flex-wrap gap-x-5 gap-y-1.5 text-sm text-highlighted">
          <li v-if="!result.audience.conditions.length" class="font-medium text-warning">Everyone: the rule has no filter.</li>
          <li v-for="(c, i) in result.audience.conditions" :key="i" class="flex items-center gap-2">
            <UBadge v-if="result.audience.kinds?.[i]" :label="result.audience.kinds[i]" variant="soft" color="neutral" size="sm" />{{ c }}
          </li>
          <li class="flex items-center gap-2 text-muted">
            <UBadge label="Consent" variant="soft" color="primary" size="sm" />{{ consent }}
          </li>
        </ul>
      </div>
      </Transition>
      <details v-if="view.versions.length > 1" class="mt-3 text-sm">
        <summary class="cursor-pointer text-muted outline-none">Versions ({{ view.versions.length }})</summary>
        <!-- Every version, oldest first, the current one last; what each clarification added in purple. -->
        <div v-for="(v, vi) in view.versions" :key="v.version" class="mt-2 border-s-2 ps-3"
          :class="v.version === view.brief.version ? 'border-primary' : 'border-default'">
          <div class="text-xs text-muted">v{{ v.version }} · {{ v.source === 'user' ? 'written' : v.source === 'clarification' ? 'clarified' : v.source }}
            <template v-if="v.version === view.brief.version"> · current</template></div>
          <!-- what this version took out of the one before, struck; what it put in, purple -->
          <p class="whitespace-pre-wrap"><template v-for="(p, pi) in changes(vi)" :key="pi"><span
            :class="p.removed ? 'line-through text-dimmed' : p.added ? 'text-primary font-semibold' : ''">{{ p.text }}</span></template></p>
        </div>
      </details>
    </UCard>

    <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
    <!-- What the plan says, one state at a time in one transition: the old one leaves, then the new
         one comes in (separate transitions let the audience arrive under the leaving planning card
         and jump up when it went). -->
    <Transition name="swap" mode="out-in">
      <UCard v-if="result.status === 'planning'" key="planning">
        <PlanningProgress :progress="result.progress" />
      </UCard>

      <div v-else-if="result.status === 'clarify'" :key="`clarify${view.plan.id}`" class="flex flex-col gap-3">
        <UAlert v-if="unmapped.length" color="warning" variant="subtle" icon="i-lucide-circle-slash"
          :title="`Not applied: ${unmapped.map((u) => `“${u.phrase}”`).join(', ')}`" :description="unmapped.map((u) => u.reason).join(' · ')" />
        <Questions id="step-clarify" :questions="result.questions" :busy="busy" @answer="answer" />
      </div>

      <div v-else-if="result.status === 'ready'" :key="`ready${view.plan.id}`" class="flex flex-col gap-3">
        <!-- Not applied: a quiet line, and none once clarification settled it (the struck words in the
             versions already say it). -->
        <p v-if="unmapped.length && !parts.clarified.length" class="flex items-center gap-1.5 text-xs text-muted"
          :title="unmapped.map((u) => u.reason).join(' · ')">
          <UIcon name="i-lucide-circle-slash" class="size-3.5" />Not applied: {{ unmapped.map((u) => `“${u.phrase}”`).join(', ') }}
        </p>
        <AudiencePanel id="step-audience" :audience="result.audience" />
      </div>

      <UAlert v-else-if="result.status === 'reject'" key="reject" color="error" variant="subtle" icon="i-lucide-ban"
        :title="view.brief.version > 1 ? 'Your last answer cannot be used' : 'This brief cannot be run'">
        <template v-if="view.brief.version > 1" #actions>
          <UButton :loading="busy" size="sm" label="Undo the answer" icon="i-lucide-undo-2" @click="undo" />
        </template>
        <template #description>
          <p>{{ result.reason }}</p>
          <ul v-if="result.findings.length" class="list-disc ps-5 mt-2">
            <li v-for="(f, i) in result.findings" :key="i">{{ f.kind.replace('_', ' ') }}: “{{ f.phrase }}”</li>
          </ul>
        </template>
      </UAlert>

      <UAlert v-else-if="result.status === 'error'" key="error" color="warning" variant="subtle" icon="i-lucide-triangle-alert" :title="result.error">
        <template #actions><UButton :loading="busy" size="sm" label="Try again" @click="replan" /></template>
      </UAlert>
    </Transition>
  </FlowPage>
</template>
