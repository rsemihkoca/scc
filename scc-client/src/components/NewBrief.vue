<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, errorText, fmt, type Overview } from '@/api'
import { useBriefAction } from '@/queries'
import Working from '@/components/Working.vue'

// overview: undefined while it loads. initial/answered: going back to an existing brief's first step
// (its own words in the box, what clarification settled listed under it).
const props = defineProps<{ overview: Overview | undefined; initial?: string; answered?: { question: string; answer: string }[] }>()

const router = useRouter()
const text = ref(props.initial ?? '')
const editing = props.initial !== undefined
const create = useBriefAction()

function submit(): void {
  if (create.isPending.value || !text.value.trim()) return // one brief at a time

  create.mutate(() => api.createBrief(text.value), {
    onSuccess: (v) => {
      text.value = ''
      router.push({ name: 'brief', params: { uid: v.brief.uid } })
    },
  })
}

// Starting points; each shows a different kind of filter the data supports. A click sends it.
const examples = [
  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  "Ankara ve İzmir'deki 35 yaş ve üzeri kadınlara yeni serumu e-postayla duyur.",
  'Geçen ay parfüm satın alanlara yeni koleksiyonu tanıt.',
  'Send an SMS to customers in Germany who spent more than 3000 TL in the last 6 months.',
]
</script>

<template>
  <!-- One question in the middle of the screen, the way chat tools open; examples under it. -->
  <div class="min-h-[calc(100dvh-9rem)] flex flex-col items-center justify-center gap-6 w-full max-w-3xl mx-auto">
    <div class="text-center">
      <h1 class="text-3xl font-semibold text-highlighted">{{ editing ? 'Change the brief' : 'What would you like to send?' }}</h1>
      <p v-if="overview" class="text-sm text-muted mt-2">
        {{ overview.tenant.name }} · {{ fmt(overview.contacts) }} contacts ·
        SMS opt-in {{ fmt(overview.sms_granted) }} · email opt-in {{ fmt(overview.email_granted) }}
      </p>
    </div>

    <UChatPrompt v-model="text" :maxlength="2000" placeholder="Describe who you want to reach and what to send…"
      variant="subtle" class="w-full" :ui="{ root: 'rounded-3xl' }" @submit="submit">
      <UChatPromptSubmit :status="create.isPending.value ? 'submitted' : 'ready'" />
    </UChatPrompt>

    <!-- Going back: what was settled before, and what sending does (a new brief; this one stays). -->
    <div v-if="editing" class="w-full flex flex-col gap-1 text-sm">
      <p v-for="(a, i) in answered ?? []" :key="i" class="text-muted truncate">
        <UIcon name="i-lucide-circle-check" class="size-3.5 text-primary align-[-2px] me-1" />{{ a.question }} → <span class="text-default">{{ a.answer }}</span>
      </p>
      <p class="text-xs text-dimmed">Sending plans it again as a new brief, asking again what is unclear; this one stays as it is.</p>
    </div>

    <div class="min-h-6">
      <Transition name="fade" mode="out-in">
        <Working v-if="create.isPending.value" key="w" label="Starting the brief" />
        <UAlert v-else-if="create.isError.value" key="e" color="error" variant="subtle" :title="errorText(create.error.value)" />
      </Transition>
    </div>

    <Transition name="fade">
      <div v-if="!create.isPending.value && !text && !editing" class="grid gap-2 sm:grid-cols-2 w-full">
        <button v-for="(e, i) in examples" :key="i" type="button"
          class="text-start text-sm rounded-xl px-4 py-3 ring ring-default hover:bg-elevated transition-colors text-muted hover:text-highlighted"
          @click="text = e; submit()">
          {{ e }}
        </button>
        <p class="sm:col-span-2 text-center text-xs text-dimmed mt-1">Data: city, country, gender, language, age, sign-up, views, cart adds, purchases, spend.</p>
      </div>
    </Transition>
  </div>
</template>
