<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getOverview, type Overview } from './api'

const overview = ref<Overview | null>(null)
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    overview.value = await getOverview()
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})

const fmt = (n: number): string => n.toLocaleString('en-US')
</script>

<template>
  <UApp>
    <UContainer class="max-w-3xl py-10 flex flex-col gap-6">
      <h1 class="text-2xl font-bold text-highlighted">Smart Campaign Composer</h1>

      <UAlert v-if="error" color="error" variant="subtle" :title="error" />

      <template v-if="overview">
        <p class="text-muted">{{ overview.brand.name }} · {{ overview.brand.sector }} · {{ overview.brand.currency }}</p>

        <div class="grid grid-cols-3 gap-3">
          <UCard>
            <div class="text-xs text-muted">Customers</div>
            <div class="text-2xl font-bold">{{ fmt(overview.customers) }}</div>
          </UCard>
          <UCard>
            <div class="text-xs text-muted">SMS opt-in</div>
            <div class="text-2xl font-bold">{{ fmt(overview.sms_granted) }}</div>
          </UCard>
          <UCard>
            <div class="text-xs text-muted">Email opt-in</div>
            <div class="text-2xl font-bold">{{ fmt(overview.email_granted) }}</div>
          </UCard>
        </div>

        <p class="text-sm text-muted">
          Events: {{ fmt(overview.events.page_view) }} page views ·
          {{ fmt(overview.events.cart_add) }} cart adds ·
          {{ fmt(overview.events.purchase) }} purchases
        </p>
      </template>
    </UContainer>
  </UApp>
</template>
