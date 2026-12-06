<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, errorText, fmt, type Overview } from '@/api'
import { useBriefAction } from '@/queries'
import Working from '@/components/Working.vue'
import Composer from '@/components/Composer.vue'

// overview: undefined while it loads. initial/answered: going back to an existing brief's first step
// (its own words in the box, what clarification settled listed under it).
const props = defineProps<{ overview: Overview | undefined; initial?: string; answered?: { question: string; answer: string }[] }>()

const router = useRouter()
const text = ref(props.initial ?? '')
const editing = props.initial !== undefined
const create = useBriefAction()

// Sends a brief: the box's text, or an example as it is (an example never passes through the box,
// so the box does not grow and shrink on the way). Nothing on this screen changes after sending:
// the brief's page takes over (clearing the box first made it jump).
function submit(example?: string): void {
  const brief = example ?? text.value
  if (create.isPending.value || !brief.trim()) return // one brief at a time
  create.mutate(() => api.createBrief(brief), {
    onSuccess: (v) => router.push({ name: 'brief', params: { uid: v.brief.uid } }),
  })
}

// Starting points; each shows a different kind of filter the data supports. A click sends it.
const examples = [
  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  "Ankara ve İzmir'deki 35 yaş ve üzeri kadınlara yeni serumu e-postayla duyur.",
  'Geçen ay parfüm satın alanlara yeni koleksiyonu tanıt.',
  'Send an SMS to customers in Germany who spent more than 3000 TL in the last 6 months.',
  'Sadık müşterilerimize yeni parfüm koleksiyonunu duyur.', // unclear on purpose: the AI asks what "sadık" means
]
</script>

<template>
  <!-- One question in the middle of the screen, the way chat tools open; examples under it. -->
  <!-- Anchored a third of the way down, not centred: when the box grows or the examples go, nothing
       above it moves (centring made the whole column jump with every line). -->
  <div class="pt-[22dvh] flex flex-col items-center gap-6 w-full max-w-3xl mx-auto">
    <div class="text-center">
      <h1 class="text-3xl font-semibold text-highlighted">{{ editing ? 'Change the brief' : 'What would you like to send?' }}</h1>
      <p v-if="overview" class="text-sm text-muted mt-2">
        {{ overview.tenant.name }} · {{ fmt(overview.contacts) }} contacts ·
        SMS opt-in {{ fmt(overview.sms_granted) }} · email opt-in {{ fmt(overview.email_granted) }}
      </p>
    </div>

    <Composer v-model="text" placeholder="Describe who you want to reach and what to send…" :busy="create.isPending.value" @submit="submit()" />

    <!-- Going back: what was settled before, and what sending does (a new brief; this one stays). -->
    <div v-if="editing" class="w-full flex flex-col gap-1 text-sm">
      <p v-for="(a, i) in answered ?? []" :key="i" class="text-muted truncate">
        <UIcon name="i-lucide-circle-check" class="size-3.5 text-primary align-[-2px] me-1" />{{ a.question }} → <span class="text-default">{{ a.answer }}</span>
      </p>
      <p class="text-xs text-dimmed text-center">Sending plans it again as a new brief, asking again what is unclear; this one stays as it is.</p>
    </div>

    <div class="min-h-6">
      <Transition name="fade" mode="out-in">
        <Working v-if="create.isPending.value" key="w" label="Starting the brief" />
        <UAlert v-else-if="create.isError.value" key="e" color="error" variant="subtle" :title="errorText(create.error.value)" />
      </Transition>
    </div>

    <div v-if="!editing" class="grid gap-2 sm:grid-cols-2 w-full transition-opacity duration-200"
      :class="!text ? 'opacity-100' : 'opacity-0 pointer-events-none'">
        <button v-for="(e, i) in examples" :key="i" type="button"
          class="text-start text-sm rounded-xl px-4 py-3 ring ring-default hover:bg-elevated transition-colors text-muted hover:text-highlighted"
          @click="submit(e)">
          {{ e }}
        </button>
        <p class="sm:col-span-2 text-center text-xs text-dimmed mt-1">Data: city, country, gender, language, age, sign-up, views, cart adds, purchases, spend.</p>
    </div>
  </div>
</template>
