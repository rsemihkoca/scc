<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, errorText, type AnswerInput, type BriefView } from '../api'
import Questions from './Questions.vue'
import AudiencePanel from './AudiencePanel.vue'
import FeedbackPanel from './FeedbackPanel.vue'

const props = defineProps<{ view: BriefView }>()
const emit = defineEmits<{ updated: [view: BriefView] }>()

const busy = ref(false)
const error = ref<string[]>([]) // the last action's error, if any
const result = computed(() => props.view.plan.outcome)

const statusColor = { draft: 'neutral', clarifying: 'warning', audience_ready: 'success', rejected: 'error' } as const
const when = (iso: string): string =>
  new Date(iso).toLocaleString('en-GB', { timeZone: 'Europe/Istanbul', dateStyle: 'medium', timeStyle: 'short' })

async function run(f: () => Promise<BriefView>): Promise<void> {
  busy.value = true
  error.value = []
  try {
    emit('updated', await f())
  } catch (e) {
    error.value = [errorText(e)]
    if (errorText(e).includes('no longer current')) {
      emit('updated', await api.brief(props.view.brief.id)) // someone answered first: show the current state
    }
  } finally {
    busy.value = false
  }
}

const answer = (answers: AnswerInput[]) => run(() => api.answer(props.view.brief.id, props.view.plan.id, answers))
const replan = () => run(() => api.replan(props.view.brief.id))
</script>

<template>
  <div class="flex flex-col gap-4">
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

    <UAlert v-for="(e, i) in error" :key="i" color="error" variant="subtle" :title="e" />
    <div v-if="busy" class="text-sm text-muted">Reading the brief and counting the audience…</div>

    <Questions v-if="result.status === 'clarify'" :key="view.plan.id" :questions="result.questions" :busy="busy" @answer="answer" />

    <AudiencePanel v-if="result.status === 'ready'" :audience="result.audience" />

    <UAlert v-if="result.status === 'reject'" color="error" variant="subtle" icon="i-lucide-ban" title="This brief cannot be run">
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

    <FeedbackPanel v-if="result.status !== 'error'" :feedback="result.feedback" />
  </div>
</template>
