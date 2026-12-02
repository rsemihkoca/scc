<script setup lang="ts">
import { onMounted, ref } from 'vue'

type Health = { status: string; version: string; time: string }

const health = ref<Health | null>(null)
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    const res = await fetch('/api/health')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    health.value = (await res.json()) as Health
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})
</script>

<template>
  <main>
    <h1>Smart Campaign Composer</h1>
    <p v-if="health">Backend: {{ health.status }} · {{ health.version }} · {{ health.time }}</p>
    <p v-else-if="error">Backend'e ulaşılamadı: {{ error }}</p>
    <p v-else>Backend kontrol ediliyor…</p>
  </main>
</template>

<style>
body { margin: 0; font-family: system-ui, sans-serif; background: #f5f6f8; color: #141922; }
main { max-width: 720px; margin: 0 auto; padding: 48px 16px; }
</style>
