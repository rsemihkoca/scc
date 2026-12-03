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
  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  'Son 90 gündür alışveriş yapmayan cilt bakımı müşterilerini geri kazan.',
  'Son 7 günde kayıt olan yeni üyelere hoş geldin mesajı.',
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
    error.value = err instanceof ApiError ? err.message : 'Kaydedilemedi, tekrar dene'
  } finally {
    loading.value = false
  }
}

const fmt = (n: number) => n.toLocaleString('tr-TR')
</script>

<template>
  <UDashboardPanel id="new" class="min-h-0" :ui="{ body: 'p-0 sm:p-0' }">
    <template #header>
      <UDashboardNavbar title="Yeni kampanya">
        <template #leading><UDashboardSidebarCollapse /></template>
      </UDashboardNavbar>
    </template>
    <template #body>
      <UContainer class="flex-1 flex flex-col justify-center gap-6 py-8 max-w-3xl">
        <div>
          <h1 class="text-2xl sm:text-3xl text-highlighted font-bold">Merhaba {{ me?.name }}, ne göndermek istiyorsun?</h1>
          <p v-if="overview" class="mt-2 text-sm text-muted">
            {{ overview.brand.name }} · {{ fmt(overview.customers) }} müşteri ·
            SMS izni {{ fmt(overview.sms_granted) }} · email izni {{ fmt(overview.email_granted) }}
          </p>
        </div>

        <UChatPrompt
          v-model="brief"
          :status="loading ? 'submitted' : 'ready'"
          :maxlength="2000"
          placeholder="Kimlere, ne göndermek istediğini yaz…"
          variant="subtle"
          @submit="submit"
        >
          <UChatPromptSubmit :status="loading ? 'submitted' : 'ready'" />
        </UChatPrompt>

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
