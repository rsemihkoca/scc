<script setup lang="ts">
import { computed, reactive } from 'vue'
import { fmt, type AnswerInput, type Question } from '../api'

const props = defineProps<{ questions: Question[]; busy: boolean }>()
const emit = defineEmits<{ answer: [answers: AnswerInput[]] }>()

// Per question: an option index, 'text' for "other", or 'none' until the marketer chooses.
// Nothing is preselected: every reading must be chosen on purpose.
type Pick = number | 'text' | 'none'
const pick = reactive<Pick[]>(props.questions.map(() => 'none'))
const other = reactive<string[]>(props.questions.map(() => ''))

const complete = computed(() =>
  pick.every((p, i) => p !== 'none' && (p !== 'text' || other[i]!.trim() !== '')),
)

function submit(): void {
  const answers: AnswerInput[] = pick.map((p, i) =>
    p === 'text'
      ? { question: i, choice: { kind: 'text', text: other[i]! } }
      : { question: i, choice: { kind: 'option', index: p as number } },
  )
  emit('answer', answers)
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex items-center gap-2">
        <UIcon name="i-lucide-circle-help" class="text-primary" />
        <span class="font-semibold">A few things to clarify</span>
      </div>
      <p class="text-sm text-muted mt-1">Each option shows exactly how many people it reaches. Your answers become a new version of the brief.</p>
    </template>

    <div class="flex flex-col gap-6">
      <fieldset v-for="(q, qi) in questions" :key="qi" class="flex flex-col gap-2" :disabled="busy">
        <legend class="text-sm font-medium text-highlighted mb-2">
          <UBadge :label="q.topic" variant="subtle" size="sm" class="me-2" />{{ q.question }}
        </legend>
        <label v-for="(o, oi) in q.options" :key="oi"
          class="flex flex-col gap-1 rounded-md border border-default px-3 py-2 cursor-pointer"
          :class="{ 'ring-2 ring-primary': pick[qi] === oi }">
          <span class="flex items-center justify-between gap-3">
            <span class="flex items-center gap-2">
              <input v-model="pick[qi]" type="radio" :value="oi" :name="'q' + qi" />
              <span>{{ o.label }}</span>
            </span>
            <span class="text-xs text-muted whitespace-nowrap">
              {{ fmt(o.counts.total) }} people · SMS {{ fmt(o.counts.sms) }} · email {{ fmt(o.counts.email) }}
            </span>
          </span>
          <!-- what this option counts, written by code from its rule (D22) -->
          <span class="ps-6 text-xs text-muted">
            {{ (o.conditions ?? []).length ? o.conditions.join(' · ') : o.conditions ? 'everyone, no filter' : '' }}
          </span>
        </label>
        <label class="flex items-center gap-2 rounded-md border border-dashed border-default px-3 py-2"
          :class="{ 'ring-2 ring-primary': pick[qi] === 'text' }">
          <input v-model="pick[qi]" type="radio" value="text" :name="'q' + qi" />
          <UInput v-model="other[qi]" :maxlength="300" placeholder="Other: in your own words" variant="none" class="flex-1" @focus="pick[qi] = 'text'" />
        </label>
      </fieldset>
    </div>

    <template #footer>
      <UButton :loading="busy" :disabled="!complete" label="Continue" icon="i-lucide-arrow-right" @click="submit" />
    </template>
  </UCard>
</template>
