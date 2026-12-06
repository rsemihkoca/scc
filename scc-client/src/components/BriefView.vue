<script setup lang="ts">
import { computed } from 'vue'
import { api, errorText, type AnswerInput, type BriefView } from '@/api'
import { useBriefAction } from '@/queries'
import Questions from '@/components/Questions.vue'
import AudiencePanel from '@/components/AudiencePanel.vue'
import FlowPage from '@/components/FlowPage.vue'
import { useLibrary } from '@/library'
import { briefParts } from '@/brief'
import PlanningProgress from '@/components/PlanningProgress.vue'

const props = defineProps<{ view: BriefView }>()
const result = computed(() => props.view.plan.outcome)
const action = useBriefAction() // answer, retry, undo
const { copyId } = useLibrary()
const parts = computed(() => briefParts(props.view.brief.text))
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
      <p class="whitespace-pre-wrap line-clamp-2" :title="parts.said">{{ parts.said }}</p>
      <!-- What clarification settled, as answers to questions, not as text glued to the brief. -->
      <ul v-if="parts.clarified.length" class="mt-2 flex flex-col gap-1 text-sm">
        <li v-for="(c, i) in parts.clarified" :key="i" class="flex items-baseline gap-2 min-w-0">
          <UIcon name="i-lucide-circle-check" class="size-3.5 text-primary shrink-0 self-center" />
          <span class="text-muted truncate shrink" :title="c.question">{{ c.question }}</span>
          <UIcon name="i-lucide-arrow-right" class="size-3 text-dimmed shrink-0 self-center" />
          <span class="text-highlighted font-medium shrink-0 max-w-[50%] truncate" :title="c.answer">{{ c.answer }}</span>
        </li>
      </ul>
      <p class="flex items-center gap-1.5 text-xs text-muted mt-2 min-w-0">
        <UTooltip text="Copy the brief id">
          <button type="button" class="flex items-center gap-1 font-mono hover:text-primary transition-colors shrink-0" @click="copyId(view.brief.uid)">
            {{ view.brief.uid.slice(0, 8) }}<UIcon name="i-lucide-copy" class="size-3" />
          </button>
        </UTooltip>
        <span class="truncate">· v{{ view.brief.version }} · {{ when(view.brief.created_at) }} · {{ view.plan.model }} · {{ (view.plan.duration_ms / 1000).toFixed(1) }}s
          · counts as of {{ when(view.plan.reference_at) }}</span>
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
        <summary class="cursor-pointer text-muted">Earlier versions ({{ view.versions.length - 1 }})</summary>
        <div v-for="v in view.versions.slice(0, -1)" :key="v.version" class="mt-2 border-s-2 border-default ps-3">
          <div class="text-xs text-muted">v{{ v.version }} · {{ v.source }}</div>
          <p class="whitespace-pre-wrap">{{ briefParts(v.text).said }}</p>
          <p v-for="(c, i) in briefParts(v.text).clarified" :key="i" class="text-xs text-muted">{{ c.question }} → {{ c.answer }}</p>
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
        <UAlert v-if="unmapped.length" color="warning" variant="subtle" icon="i-lucide-circle-slash"
          :title="`Not applied: ${unmapped.map((u) => `“${u.phrase}”`).join(', ')}`" :description="unmapped.map((u) => u.reason).join(' · ')" />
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
