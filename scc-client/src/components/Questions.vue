<script setup lang="ts">
// The open questions, one at a time and side by side: each option is a card with what it would
// count. Choosing one slides the next question in; the last choice can be sent. Everything fits on
// one screen, nothing to scroll.
import { computed, reactive, ref } from 'vue'
import { fmt, type AnswerInput, type Question } from '@/api'

const props = defineProps<{ questions: Question[]; busy: boolean }>()
const emit = defineEmits<{ answer: [answers: AnswerInput[]] }>()

// Per question: an option index, 'text' for "other", or 'none' until the marketer chooses.
// Nothing is preselected: every reading must be chosen on purpose.
type Pick = number | 'text' | 'none'
const pick = reactive<Pick[]>(props.questions.map(() => 'none'))
const other = reactive<string[]>(props.questions.map(() => ''))
const at = ref(0)
const dir = ref<'slide-left' | 'slide-right'>('slide-left')
const q = computed(() => props.questions[at.value]!)
const last = computed(() => at.value === props.questions.length - 1)

const answered = (i: number) => pick[i] !== 'none' && (pick[i] !== 'text' || other[i]!.trim() !== '')
const complete = computed(() => pick.every((_, i) => answered(i)))

function go(i: number): void {
  if (i < 0 || i >= props.questions.length || i === at.value) return
  dir.value = i > at.value ? 'slide-left' : 'slide-right'
  at.value = i
}
function choose(i: number): void {
  const q = at.value
  pick[q] = i
  if (!last.value) setTimeout(() => { if (at.value === q) go(q + 1) }, 180) // the choice shows, then the next question
}

function submit(): void {
  if (props.busy || !complete.value) return // once
  const answers: AnswerInput[] = pick.map((p, i) =>
    p === 'text'
      ? { question: i, choice: { kind: 'text', text: other[i]! } }
      : { question: i, choice: { kind: 'option', index: p as number } },
  )
  emit('answer', answers)
}
</script>

<template>
  <UCard :ui="{ body: 'p-4 sm:p-5' }">
    <div class="flex items-center justify-between gap-3 mb-4">
      <span class="flex items-center gap-2 font-semibold">
        <UIcon name="i-lucide-circle-help" class="text-primary" /> A few things to clarify
      </span>
      <!-- one dot per question: done, here, to come; a click goes there -->
      <div class="flex items-center gap-1.5">
        <button v-for="(_, i) in questions" :key="i" type="button" :aria-label="`Question ${i + 1}`"
          class="h-2 rounded-full transition-all duration-300"
          :class="[i === at ? 'w-6 bg-primary' : 'w-2', i !== at && answered(i) ? 'bg-primary/60' : i !== at ? 'bg-accented' : '']"
          @click="go(i)" />
        <span class="ms-2 text-xs text-muted tabular-nums">{{ at + 1 }} / {{ questions.length }}</span>
      </div>
    </div>

    <div class="relative overflow-hidden">
      <Transition :name="dir" mode="out-in">
        <fieldset :key="at" class="flex flex-col gap-3" :disabled="busy">
          <legend class="text-sm font-medium text-highlighted mb-3">
            <UBadge :label="q.topic" variant="subtle" size="sm" class="me-2" />{{ q.question }}
          </legend>
          <div class="grid gap-2" :class="q.options.length > 2 ? 'sm:grid-cols-3' : 'sm:grid-cols-2'">
            <button v-for="(o, oi) in q.options" :key="oi" type="button" :disabled="o.counts.total === 0"
              class="flex flex-col gap-1.5 text-start rounded-lg border px-3 py-2.5 transition-all duration-200 hover:border-primary/60"
              :title="(o.conditions ?? []).length ? o.conditions.join(' · ') : 'everyone, no filter'"
              :class="o.counts.total === 0 ? 'border-dashed border-default opacity-50 cursor-not-allowed'
                : pick[at] === oi ? 'border-primary ring-2 ring-primary/40 bg-primary/5' : 'border-default'"
              @click="choose(oi)">
              <span class="font-medium text-highlighted">{{ o.label }}</span>
              <span class="text-2xl font-bold tabular-nums text-highlighted">{{ fmt(o.counts.total) }}</span>
              <!-- An option nobody matches cannot be chosen: it would make an empty campaign. -->
              <span v-if="o.counts.total === 0" class="text-xs text-muted">No one matches this reading today; write another reading below</span>
              <span v-if="o.counts.total > 0" class="flex items-center gap-2 text-xs text-muted">
                <UIcon name="i-lucide-message-square" class="size-3.5" />{{ fmt(o.counts.sms) }}
                <UIcon name="i-lucide-mail" class="size-3.5" />{{ fmt(o.counts.email) }}
              </span>
            </button>
          </div>
          <label class="flex items-center gap-2 rounded-lg border border-dashed px-3 py-1.5 transition-colors"
            :class="pick[at] === 'text' ? 'border-primary' : 'border-default'">
            <UIcon name="i-lucide-pencil" class="size-4 text-muted" />
            <UInput v-model="other[at]" :maxlength="300" placeholder="Other: in your own words" variant="none" class="flex-1"
              @focus="pick[at] = 'text'" @keydown.enter="last ? submit() : go(at + 1)" />
          </label>
        </fieldset>
      </Transition>
    </div>

    <div class="flex items-center justify-between mt-4">
      <UButton label="Back" icon="i-lucide-arrow-left" variant="ghost" color="neutral" :disabled="at === 0" @click="go(at - 1)" />
      <UButton v-if="!last" label="Next" trailing-icon="i-lucide-arrow-right" :disabled="!answered(at)" @click="go(at + 1)" />
      <UButton v-else :loading="busy" :disabled="!complete" label="Continue" trailing-icon="i-lucide-arrow-right" @click="submit" />
    </div>
  </UCard>
</template>
