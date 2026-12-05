<script setup lang="ts">
import { ref } from 'vue'
import { api, errorText, fmt, type BriefView, type Load, type Overview } from '../api'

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

</script>

<template>
  <div class="flex flex-col gap-6 my-auto">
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

    <p v-if="saving" class="text-sm text-muted">Reading your brief and counting the audience…</p>
    <UAlert v-for="(e, i) in error" :key="i" color="error" variant="subtle" :title="e" />
  </div>
</template>
