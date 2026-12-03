<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, me, refreshCampaigns, ApiError, type Overview } from '../api'

defineProps<{ overview: Overview | null }>()

const router = useRouter()
const brief = ref('')
const loading = ref(false)
const error = ref<string | null>(null)

const examples = [
  'Send a 30% discount reminder to users in Istanbul who added items to their cart in the last 30 days but did not purchase. Friendly but short.',
  'Win back skincare customers who have not purchased in the last 90 days.',
  'Welcome message for new members who signed up in the last 7 days.',
]

async function submit() {
  if (!brief.value.trim()) return
  error.value = null
  loading.value = true
  try {
    const c = await api.createCampaign(brief.value)
    await refreshCampaigns()
    await router.push(`/c/${c.id}`)
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : 'Could not save, please try again'
  } finally {
    loading.value = false
  }
}

const fmt = (n: number) => n.toLocaleString('en-US')
</script>

<template>
  <UDashboardPanel id="new" class="min-h-0" :ui="{ body: 'p-0 sm:p-0' }">
    <template #header>
      <UDashboardNavbar title="New campaign">
        <template #leading><UDashboardSidebarCollapse /></template>
      </UDashboardNavbar>
    </template>
    <template #body>
      <UContainer class="flex-1 flex flex-col justify-center gap-6 py-8 max-w-3xl">
        <div>
          <h1 class="text-2xl sm:text-3xl text-highlighted font-bold">Hi {{ me?.name }}, what would you like to send?</h1>
          <p v-if="overview" class="mt-2 text-sm text-muted">
            {{ overview.brand.name }} · {{ fmt(overview.customers) }} customers ·
            SMS opt-in {{ fmt(overview.sms_granted) }} · email opt-in {{ fmt(overview.email_granted) }}
          </p>
        </div>

        <UChatPrompt
          v-model="brief"
          :status="loading ? 'submitted' : 'ready'"
          :maxlength="2000"
          placeholder="Describe who you want to reach and what to send…"
          variant="subtle"
          @submit="submit"
        >
          <UChatPromptSubmit :status="loading ? 'submitted' : 'ready'" />
        </UChatPrompt>

        <p v-if="loading" class="text-sm text-muted">Reading your brief and counting the audience…</p>
        <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" :title="error" />

        <div class="flex flex-wrap gap-2">
          <UButton
            v-for="ex in examples"
            :key="ex"
            :label="ex.length > 60 ? ex.slice(0, 60) + '…' : ex"
            size="sm"
            color="neutral"
            variant="outline"
            class="rounded-full"
            @click="brief = ex"
          />
        </div>
      </UContainer>
    </template>
  </UDashboardPanel>
</template>
