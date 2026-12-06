<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { api, errorText, type AnswerInput, type BriefView } from '../api'
import Questions from './Questions.vue'
import AudiencePanel from './AudiencePanel.vue'
import FeedbackPanel from './FeedbackPanel.vue'
import Steps from './Steps.vue'

const props = defineProps<{ view: BriefView }>()
const emit = defineEmits<{ updated: [view: BriefView] }>()

const busy = ref(false)
const error = ref<string[]>([]) // the last action's error, if any
const result = computed(() => props.view.plan.outcome)

// The step of the whole flow this brief is at.
const step = computed<number>(() => {
  switch (result.value.status) {
    case 'ready': return 2
    case 'clarify': return 1
    default: return props.view.brief.version > 1 ? 1 : 0
  }
})

// A version being planned (by this tab, another tab or another marketer): poll until it is done.
let timer: ReturnType<typeof setTimeout> | undefined
watch(() => [props.view.plan.id, result.value.status] as const, ([, status]) => {
  clearTimeout(timer)
  error.value = []
  if (status !== 'planning') return
  poll(2000)
}, { immediate: true })

// Keeps polling through a failed request (the service may be restarting), slower each time.
function poll(delay: number): void {
  timer = setTimeout(async () => {
    try {
      emit('updated', await api.brief(props.view.brief.id))
    } catch (e) {
      error.value = [errorText(e)]
      poll(Math.min(delay * 2, 15000))
    }
  }, delay)
}

// An attempt "planning" for over 3 minutes was cut off (the service stopped): it can be retried.
const stuck = computed(() =>
  result.value.status === 'planning' && Date.now() - new Date(result.value.since).getTime() > 3 * 60 * 1000)
onUnmounted(() => clearTimeout(timer))

// Unmapped audience filters are shown at the top: the count below does not include them.
const unmapped = computed(() => (result.value.status === 'ready' ? result.value.feedback.unmapped : []))

const statusColor = { draft: 'neutral', clarifying: 'warning', audience_ready: 'success', rejected: 'error' } as const
const when = (iso: string): string =>
  new Date(iso).toLocaleString('en-GB', { timeZone: 'Europe/Istanbul', dateStyle: 'medium', timeStyle: 'short' })

async function run(f: () => Promise<BriefView>): Promise<void> {
  busy.value = true
  error.value = []
  try {
    emit('updated', await f())
  } catch (e) {
    const msg = errorText(e)
    if (/no longer current|being planned|has changed/.test(msg)) {
      emit('updated', await api.brief(props.view.brief.id)) // someone else acted first: show the current state
    }
    error.value = [msg]
  } finally {
    busy.value = false
  }
}

const answer = (answers: AnswerInput[]) => run(() => api.answer(props.view.brief.id, props.view.plan.id, answers))
const replan = () => run(() => api.replan(props.view.brief.id))
const undo = () => run(() => api.undo(props.view.brief.id, props.view.plan.id))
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

    <UAlert v-for="(e, i) in error" :key="i" color="error" variant="subtle" :title="e" />
    <UAlert v-if="stuck" color="warning" variant="subtle" icon="i-lucide-triangle-alert"
      title="Planning this brief was interrupted (the service restarted).">
      <template #actions><UButton :loading="busy" size="sm" label="Try again" @click="replan" /></template>
    </UAlert>
    <UAlert v-else-if="busy || result.status === 'planning'" color="neutral" variant="subtle" icon="i-lucide-loader-circle"
      :ui="{ icon: 'animate-spin' }" title="Reading the brief and counting the audience…"
      description="This takes about 10 seconds. You can leave this page; the result is kept." />

    <UAlert v-if="unmapped.length" color="warning" variant="subtle" icon="i-lucide-circle-slash"
      :title="`${unmapped.length} requested filter${unmapped.length > 1 ? 's were' : ' was'} not applied: the audience below is wider than the brief`"
      :description="unmapped.map((u) => `“${u.phrase}”: ${u.reason}`).join(' · ')" />

    <Questions v-if="result.status === 'clarify'" :key="view.plan.id" :questions="result.questions" :busy="busy" @answer="answer" />

    <AudiencePanel v-if="result.status === 'ready'" :audience="result.audience" />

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
