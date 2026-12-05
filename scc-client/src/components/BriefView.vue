<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type AnswerInput, type BriefView } from '../api'
import Questions from './Questions.vue'
import AudiencePanel from './AudiencePanel.vue'
import FeedbackPanel from './FeedbackPanel.vue'

const props = defineProps<{ view: BriefView }>()
const emit = defineEmits<{ updated: [view: BriefView] }>()

const busy = ref(false)
const error = ref<string | null>(null)
const result = computed(() => props.view.plan?.result ?? null)

const statusColor = { draft: 'neutral', clarifying: 'warning', audience_ready: 'success', rejected: 'error' } as const
const when = (iso: string): string =>
  new Date(iso).toLocaleString('en-GB', { timeZone: 'Europe/Istanbul', dateStyle: 'medium', timeStyle: 'short' })

async function run(f: () => Promise<BriefView>): Promise<void> {
  busy.value = true
  error.value = null
  try {
    emit('updated', await f())
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
  }
}

const answer = (answers: AnswerInput[]) => run(() => api.answer(props.view.brief.id, answers))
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
        <template v-if="view.plan"> · {{ view.plan.model }} · {{ view.plan.prompt_version }} · {{ (view.plan.duration_ms / 1000).toFixed(1) }}s</template>
      </p>
      <details v-if="view.versions.length > 1" class="mt-3 text-sm">
        <summary class="cursor-pointer text-muted">Earlier versions ({{ view.versions.length - 1 }})</summary>
        <div v-for="v in view.versions.slice(0, -1)" :key="v.version" class="mt-2 border-s-2 border-default ps-3">
          <div class="text-xs text-muted">v{{ v.version }} · {{ v.source }}</div>
          <p class="whitespace-pre-wrap">{{ v.text }}</p>
        </div>
      </details>
    </UCard>

    <UAlert v-if="error" color="error" variant="subtle" :title="error" />
    <div v-if="busy" class="text-sm text-muted">Reading the brief and counting the audience…</div>

    <template v-if="result">
      <Questions v-if="result.status === 'clarify' && result.questions" :key="view.plan!.id" :questions="result.questions" @answer="answer" />

      <AudiencePanel v-if="result.status === 'ready' && result.audience" :audience="result.audience" />

      <UAlert v-if="result.status === 'reject'" color="error" variant="subtle" icon="i-lucide-ban"
        title="This brief cannot be run" :description="result.reject_reason">
        <template v-if="result.findings?.length" #description>
          <p>{{ result.reject_reason }}</p>
          <ul class="list-disc ps-5 mt-2">
            <li v-for="f in result.findings" :key="f.phrase">{{ f.kind.replace('_', ' ') }}: “{{ f.phrase }}”</li>
          </ul>
        </template>
      </UAlert>

      <UAlert v-if="result.status === 'error'" color="warning" variant="subtle" icon="i-lucide-triangle-alert" :title="result.error">
        <template #actions><UButton :loading="busy" size="sm" label="Try again" @click="replan" /></template>
      </UAlert>

      <FeedbackPanel :feedback="result.feedback" />
    </template>
  </div>
</template>
