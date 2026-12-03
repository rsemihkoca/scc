<script setup lang="ts">
import { ref } from 'vue'
import { api, type Brief, type Overview } from '../api'

defineProps<{ overview: Overview | null }>()
const emit = defineEmits<{ created: [brief: Brief] }>()

const text = ref('')
const saving = ref(false)
const error = ref<string | null>(null)

async function submit(): Promise<void> {
  if (!text.value.trim()) return
  saving.value = true
  error.value = null
  try {
    emit('created', await api.createBrief(text.value))
    text.value = ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    saving.value = false
  }
}

const fmt = (n: number): string => n.toLocaleString('en-US')
</script>

<template>
  <div class="flex flex-col gap-6 my-auto">
    <div>
      <h1 class="text-2xl font-bold text-highlighted">What would you like to send?</h1>
      <p v-if="overview" class="text-sm text-muted mt-1">
        {{ overview.brand.name }} · {{ fmt(overview.customers) }} customers ·
        SMS opt-in {{ fmt(overview.sms_granted) }} · email opt-in {{ fmt(overview.email_granted) }}
      </p>
    </div>

    <UChatPrompt v-model="text" :maxlength="2000" placeholder="Describe who you want to reach and what to send…"
      variant="subtle" @submit="submit">
      <UChatPromptSubmit :status="saving ? 'submitted' : 'ready'" />
    </UChatPrompt>

    <UAlert v-if="error" color="error" variant="subtle" :title="error" />
  </div>
</template>
