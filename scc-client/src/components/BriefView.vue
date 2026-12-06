<script setup lang="ts">
import { computed } from 'vue'
import { api, errorText, type AnswerInput, type BriefView } from '@/api'
import { useBriefAction, useCampaign } from '@/queries'
import Questions from '@/components/Questions.vue'
import AudiencePanel from '@/components/AudiencePanel.vue'
import FeedbackPanel from '@/components/FeedbackPanel.vue'
import Steps from '@/components/Steps.vue'
import CampaignPanel from '@/components/CampaignPanel.vue'
import PlanningProgress from '@/components/PlanningProgress.vue'

const props = defineProps<{ view: BriefView }>()
const result = computed(() => props.view.plan.outcome)
const action = useBriefAction() // answer, retry, undo
const busy = computed(() => action.isPending.value)

// The step of the whole flow this brief is at: the brief's plan, then its campaign.
const campaign = useCampaign(computed(() => props.view.brief.id))
const step = computed<number>(() => {
  switch (result.value.status) {
    case 'ready': {
      const c = campaign.data.value
      if (c?.kind !== 'some' || c.value.campaign.message_version === 0) return 3
      return c.value.campaign.status === 'approved' ? 5 : 4
    }
    case 'clarify': return 1
    default: return props.view.brief.version > 1 ? 1 : 0
  }
})

// Unmapped audience filters are shown at the top: the count below does not include them.
const unmapped = computed(() => (result.value.status === 'ready' ? result.value.feedback.unmapped : []))

const statusColor = { draft: 'neutral', clarifying: 'warning', audience_ready: 'success', rejected: 'error' } as const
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
  <div class="flex flex-col gap-4">
    <Steps :current="step" />
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-bold text-highlighted">Brief #{{ view.brief.id }}</h1>
      <UBadge :label="view.brief.status.replace('_', ' ')" variant="subtle" :color="statusColor[view.brief.status]" />
    </div>

    <UCard>
      <p class="whitespace-pre-wrap">{{ view.brief.text }}</p>
      <p class="text-xs text-muted mt-3">
        Version {{ view.brief.version }} · {{ when(view.brief.created_at) }}
 · {{ view.plan.model }} · {{ view.plan.prompt_version }} · {{ (view.plan.duration_ms / 1000).toFixed(1) }}s
        · counts as of {{ when(view.plan.reference_at) }}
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
      <Questions v-if="result.status === 'clarify'" :key="view.plan.id" :questions="result.questions" :busy="busy" @answer="answer" />
    </Transition>

    <Transition name="swap" appear>
      <AudiencePanel v-if="result.status === 'ready'" :audience="result.audience" />
    </Transition>
    <CampaignPanel v-if="result.status === 'ready'" :brief-id="view.brief.id" />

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

    <FeedbackPanel v-if="result.status === 'ready' || result.status === 'clarify' || result.status === 'reject'"
      :feedback="result.feedback" :hide-unmapped="result.status === 'ready'" />
  </div>
</template>
