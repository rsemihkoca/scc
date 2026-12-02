<script setup lang="ts">
import { onMounted, ref } from 'vue'

type Health = { status: string; version: string; time: string }
type Me = { id: string; name: string; brand: string }
type Overview = {
  brand: { id: string; name: string; sector: string; currency: string }
  customers: number
  sms_granted: number
  email_granted: number
  events: Record<string, number>
  seed_anchor_at: string
}

const health = ref<Health | null>(null)
const me = ref<Me | null>(null)
const overview = ref<Overview | null>(null)
const error = ref<string | null>(null)

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`${url}: HTTP ${res.status}`)
  return (await res.json()) as T
}

const pct = (n: number, total: number) => (total ? Math.round((n / total) * 100) : 0)
const fmt = (n: number) => n.toLocaleString('tr-TR')

onMounted(async () => {
  try {
    ;[me.value, health.value, overview.value] = await Promise.all([
      getJSON<Me>('/api/me'),
      getJSON<Health>('/api/health'),
      getJSON<Overview>('/api/overview'),
    ])
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})
</script>

<template>
  <main>
    <header>
      <h1>Smart Campaign Composer</h1>
      <span v-if="me && overview" class="muted">{{ me.name }} · {{ overview.brand.name }}</span>
    </header>
    <p v-if="error" class="error">Backend'e ulaşılamadı: {{ error }}</p>
    <p v-else-if="!overview">Yükleniyor…</p>

    <section v-if="overview" class="card">
      <h2>{{ overview.brand.name }}</h2>
      <dl>
        <dt>Müşteri</dt>
        <dd>{{ fmt(overview.customers) }}</dd>
        <dt>SMS izni</dt>
        <dd>{{ fmt(overview.sms_granted) }} <small>(%{{ pct(overview.sms_granted, overview.customers) }})</small></dd>
        <dt>Email izni</dt>
        <dd>{{ fmt(overview.email_granted) }} <small>(%{{ pct(overview.email_granted, overview.customers) }})</small></dd>
        <dt>Event</dt>
        <dd>
          <span v-for="(n, t) in overview.events" :key="t" class="tag">{{ t }}: {{ fmt(n) }}</span>
        </dd>
      </dl>
      <p class="muted">Seed anı: {{ overview.seed_anchor_at }}</p>
    </section>

    <footer v-if="health" class="muted">Backend {{ health.status }} · {{ health.version }}</footer>
  </main>
</template>

<style>
body { margin: 0; font-family: system-ui, sans-serif; background: #f5f6f8; color: #141922; }
main { max-width: 720px; margin: 0 auto; padding: 48px 16px; }
header { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; flex-wrap: wrap; }
.card { background: #fff; border: 1px solid #e3e6eb; border-radius: 8px; padding: 16px 20px; }
.card h2 { margin: 0 0 12px; }
dl { display: grid; grid-template-columns: 120px 1fr; gap: 8px 12px; margin: 0; }
dt { color: #5b6472; }
dd { margin: 0; font-variant-numeric: tabular-nums; }
.tag { display: inline-block; margin-right: 8px; }
.muted { color: #5b6472; font-size: 13px; }
.error { color: #b42318; }
</style>
