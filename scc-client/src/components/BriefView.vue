<script setup lang="ts">
import { computed } from 'vue'
import { api, errorText, type AnswerInput, type BriefView } from '@/api'
import { useBriefAction } from '@/queries'
import Questions from '@/components/Questions.vue'
import AudiencePanel from '@/components/AudiencePanel.vue'
import FlowPage from '@/components/FlowPage.vue'
import { useLibrary } from '@/library'
import PlanningProgress from '@/components/PlanningProgress.vue'

const props = defineProps<{ view: BriefView }>()
const result = computed(() => props.view.plan.outcome)
const action = useBriefAction() // answer, retry, undo
const { copyId } = useLibrary()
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

    <UCard :ui="{ body: 'p-3 sm:p-4' }">
      <p class="whitespace-pre-wrap line-clamp-2" :title="view.brief.text">{{ view.brief.text }}</p>
      <p class="flex items-center gap-1.5 text-xs text-muted mt-2 min-w-0">
        <UTooltip text="Copy the brief id">
          <button type="button" class="flex items-center gap-1 font-mono hover:text-primary transition-colors shrink-0" @click="copyId(view.brief.uid)">
            {{ view.brief.uid.slice(0, 8) }}<UIcon name="i-lucide-copy" class="size-3" />
          </button>
        </UTooltip>
        <span class="truncate">· v{{ view.brief.version }} · {{ when(view.brief.created_at) }} · {{ view.plan.model }} · {{ (view.plan.duration_ms / 1000).toFixed(1) }}s
          · counts as of {{ when(view.plan.reference_at) }}</span>
      </p>
      <details v-if="view.versions.length > 1" class="mt-3 text-sm">
        <summary class="cursor-pointer text-muted">Earlier versions ({{ view.versions.length - 1 }})</summary>
        <div v-for="v in view.versions.slice(0, -1)" :key="v.version" class="mt-2 border-s-2 border-default ps-3">
          <div class="text-xs text-muted">v{{ v.version }} · {{ v.source }}</div>
          <p class="whitespace-pre-wrap">{{ v.text }}</p>
        </div>
      </details>
    </UCard>

    <UAlert v-if="action.isError.value" color="error" variant="subtle" :title="errorText(action.error.value)" />
    <Transition name="swap" mode="out-in">
      <UCard v-if="result.status === 'planning'" key="planning">
        <PlanningProgress :progress="result.progress" />
      </UCard>
    </Transition>

    <UAlert v-if="unmapped.length" color="warning" variant="subtle" icon="i-lucide-circle-slash"
      :title="`Not applied: ${unmapped.map((u) => `“${u.phrase}”`).join(', ')}`"
      :description="unmapped.map((u) => u.reason).join(' · ')" />

    <Transition name="swap" appear>
      <Questions v-if="result.status === 'clarify'" id="step-clarify" :key="view.plan.id" :questions="result.questions" :busy="busy" @answer="answer" />
    </Transition>

    <Transition name="swap" appear>
      <AudiencePanel v-if="result.status === 'ready'" id="step-audience" :audience="result.audience" />
    </Transition>
    <div v-if="result.status === 'ready'" class="flex justify-end -mt-1">
      <UButton :to="{ name: 'message', params: { uid: view.brief.uid } }" label="Continue to the message" trailing-icon="i-lucide-arrow-right" />
    </div>

    <UAlert v-if="result.status === 'reject'" color="error" variant="subtle" icon="i-lucide-ban"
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

    <UAlert v-if="result.status === 'error'" color="warning" variant="subtle" icon="i-lucide-triangle-alert" :title="result.error">
      <template #actions><UButton :loading="busy" size="sm" label="Try again" @click="replan" /></template>
    </UAlert>
  </FlowPage>
</template>
