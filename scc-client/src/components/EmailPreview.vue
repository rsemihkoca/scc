<script setup lang="ts">
// The email as an inbox shows it, with a sample name in {{first_name}}.
import { computed } from 'vue'
import { fill } from '@/message'

// footer: the unsubscribe line the system adds; each person gets a link of their own.
const props = defineProps<{ subject: string; body: string; footer: string; writing?: boolean }>()
const footerShown = computed(() => props.footer.replace('{{unsubscribe_link}}', 'https://unsubscribe.example.com/u/…'))
const subject = computed(() => fill(props.subject))
const body = computed(() => fill(props.body))
</script>

<template>
  <div class="rounded-lg ring ring-default bg-default overflow-hidden flex flex-col">
    <div class="px-4 py-3 border-b border-default bg-elevated">
      <div class="text-xs text-muted">From: L'Oréal · To: Ayşe</div>
      <div class="font-semibold text-highlighted">
        <template v-for="(part, i) in subject" :key="i"><span :class="{ 'text-primary': part.name }">{{ part.text }}</span></template>
      </div>
    </div>
    <div class="flex-1 min-h-0 px-4 py-3 text-sm whitespace-pre-wrap overflow-auto" :class="{ 'min-h-32': writing }">
      <template v-for="(part, i) in body" :key="i"><span :class="{ 'text-primary font-medium': part.name }">{{ part.text }}</span></template>
      <span v-if="writing" class="animate-pulse">▍</span>
      <span v-else class="text-muted">{{ footerShown }}</span>
    </div>
  </div>
</template>
