<script setup lang="ts">
import { reactive, ref } from 'vue'
import { fmt, type AnswerInput, type Question } from '../api'

const props = defineProps<{ questions: Question[] }>()
const emit = defineEmits<{ answer: [answers: AnswerInput[]] }>()

// For each question: the chosen option index, or -1 for "other" with free text.
const choice = reactive<number[]>(props.questions.map(() => 0))
const other = reactive<string[]>(props.questions.map(() => ''))
const sending = ref(false)

function submit(): void {
  const answers: AnswerInput[] = props.questions.map((_, i) =>
    choice[i] === -1 ? { question: i, text: other[i] } : { question: i, option: choice[i] },
  )
  sending.value = true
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
      <fieldset v-for="(q, qi) in questions" :key="qi" class="flex flex-col gap-2">
        <legend class="text-sm font-medium text-highlighted mb-2">
          <UBadge :label="q.topic" variant="subtle" size="sm" class="me-2" />{{ q.question }}
        </legend>
        <label v-for="(o, oi) in q.options" :key="oi"
          class="flex items-center justify-between gap-3 rounded-md border border-default px-3 py-2 cursor-pointer"
          :class="{ 'ring-2 ring-primary': choice[qi] === oi }">
          <span class="flex items-center gap-2">
            <input v-model="choice[qi]" type="radio" :value="oi" :name="'q' + qi" />
            <span>{{ o.label }}</span>
          </span>
          <span class="text-xs text-muted whitespace-nowrap">
            {{ fmt(o.counts.total) }} people · SMS {{ fmt(o.counts.sms) }} · email {{ fmt(o.counts.email) }}
          </span>
        </label>
        <label class="flex items-center gap-2 rounded-md border border-dashed border-default px-3 py-2"
          :class="{ 'ring-2 ring-primary': choice[qi] === -1 }">
          <input v-model="choice[qi]" type="radio" :value="-1" :name="'q' + qi" />
          <UInput v-model="other[qi]" placeholder="Other: in your own words" variant="none" class="flex-1" @focus="choice[qi] = -1" />
        </label>
      </fieldset>
    </div>

    <template #footer>
      <UButton :loading="sending" label="Continue" icon="i-lucide-arrow-right" @click="submit" />
    </template>
  </UCard>
</template>
