<script setup lang="ts">
import { ref } from 'vue'
import { api, errorText, fmt, type BriefView, type Load, type Overview } from '../api'
import Steps from './Steps.vue'

defineProps<{ overview: Load<Overview> }>()
const emit = defineEmits<{ created: [view: BriefView] }>()

const text = ref('')
const saving = ref(false)
const error = ref<string[]>([]) // the last attempt's error, if any

async function submit(): Promise<void> {
  if (saving.value || !text.value.trim()) return // one brief at a time
  saving.value = true
  error.value = []
  try {
    emit('created', await api.createBrief(text.value))
    text.value = ''
  } catch (e) {
    error.value = [errorText(e)]
  } finally {
    saving.value = false
  }
}

// Starting points; each shows a different kind of filter the data supports.
const examples = [
  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  "Ankara ve İzmir'deki 35 yaş ve üzeri kadınlara yeni serumu e-postayla duyur.",
  'Geçen ay parfüm satın alanlara yeni koleksiyonu tanıt.',
  'Send an SMS to customers in Germany who spent more than 3000 TL in the last 6 months.',
]
</script>

<template>
  <div class="flex flex-col gap-6">
    <Steps :current="0" />
    <div>
      <h1 class="text-2xl font-bold text-highlighted">What would you like to send?</h1>
      <p v-if="overview.kind === 'ready'" class="text-sm text-muted mt-1">
        {{ overview.value.tenant.name }} · {{ fmt(overview.value.contacts) }} contacts ·
        SMS opt-in {{ fmt(overview.value.sms_granted) }} · email opt-in {{ fmt(overview.value.email_granted) }}
      </p>
    </div>

    <UChatPrompt v-model="text" :maxlength="2000" placeholder="Describe who you want to reach and what to send…"
      variant="subtle" @submit="submit">
      <UChatPromptSubmit :status="saving ? 'submitted' : 'ready'" />
    </UChatPrompt>

    <div v-if="!saving && !text" class="flex flex-col gap-2">
      <span class="text-xs text-muted">Try one of these</span>
      <button v-for="(e, i) in examples" :key="i" type="button"
        class="text-start text-sm rounded-md px-3 py-2 ring ring-default hover:bg-elevated" @click="text = e">
        {{ e }}
      </button>
      <p class="text-xs text-muted">
        Available data: city, country, gender, language, age, sign-up date, page views, cart adds and purchases by
        category, spend. Not available: VIP tiers, devices, income, email opens.
      </p>
    </div>

    <p v-if="saving" class="text-sm text-muted">Reading your brief and counting the audience… (about 10 seconds)</p>
    <UAlert v-for="(e, i) in error" :key="i" color="error" variant="subtle" :title="e" />
  </div>
</template>
