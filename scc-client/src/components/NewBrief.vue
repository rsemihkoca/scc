<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, errorText, fmt, type Overview } from '@/api'
import { useBriefAction } from '@/queries'
import Steps from '@/components/Steps.vue'

defineProps<{ overview: Overview | undefined }>() // undefined while it loads

const router = useRouter()
const text = ref('')
const create = useBriefAction()

function submit(): void {
  if (create.isPending.value || !text.value.trim()) return // one brief at a time

  create.mutate(() => api.createBrief(text.value), {
    onSuccess: (v) => {
      text.value = ''
      router.push({ name: 'brief', params: { id: v.brief.id } })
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
  <div class="flex flex-col gap-6">
    <Steps :current="0" :steps="[
      { id: 'brief', title: 'Brief', icon: 'i-lucide-pencil-line', note: 'write' },
      { id: 'clarify', title: 'Clarify', icon: 'i-lucide-circle-help', note: '—' },
      { id: 'audience', title: 'Audience', icon: 'i-lucide-users', note: '—' },
      { id: 'message', title: 'Message', icon: 'i-lucide-message-square-text', note: '—' },
      { id: 'approve', title: 'Approve', icon: 'i-lucide-badge-check', note: '—' },
      { id: 'send', title: 'Send', icon: 'i-lucide-send', note: '—' },
    ]" />
    <div>
      <h1 class="text-2xl font-bold text-highlighted">What would you like to send?</h1>
      <p v-if="overview" class="text-sm text-muted mt-1">
        {{ overview.tenant.name }} · {{ fmt(overview.contacts) }} contacts ·
        SMS opt-in {{ fmt(overview.sms_granted) }} · email opt-in {{ fmt(overview.email_granted) }}
      </p>
    </div>

    <UChatPrompt v-model="text" :maxlength="2000" placeholder="Describe who you want to reach and what to send…"
      variant="subtle" @submit="submit">
      <UChatPromptSubmit :status="create.isPending.value ? 'submitted' : 'ready'" />
    </UChatPrompt>

    <div v-if="!create.isPending.value && !text" class="flex flex-col gap-2">
      <span class="text-xs text-muted">Try one of these</span>
      <button v-for="(e, i) in examples" :key="i" type="button"
        class="text-start text-sm rounded-md px-3 py-2 ring ring-default hover:bg-elevated" @click="text = e; submit()">
        {{ e }}
      </button>
      <p class="text-xs text-muted truncate">Data: city, country, gender, language, age, sign-up, views, cart adds, purchases, spend.</p>
    </div>


    <UAlert v-if="create.isError.value" color="error" variant="subtle" :title="errorText(create.error.value)" />
  </div>
</template>
