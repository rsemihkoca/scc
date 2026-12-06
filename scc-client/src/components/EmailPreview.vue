<script setup lang="ts">
// The email as an inbox shows it, with a sample name in {{first_name}}.
import { computed } from 'vue'
import { fill } from '@/message'

// footer: the unsubscribe line the system adds; each person gets a link of their own.
const props = defineProps<{ subject: string; body: string; footer: string; writing?: boolean }>()
const footerShown = computed(() => props.footer.replace('{{unsubscribe_link}}', 'https://unsubscribe.example.com/u/…'))
const subject = computed(() => fill(props.subject))
const body = computed(() => fill(props.body))
// edit: a double-click on the subject or the body asks to edit it in place (#subject, #body).
defineEmits<{ edit: [field: 'email_subject' | 'email_body'] }>()
</script>

<template>
  <div class="rounded-lg ring ring-default bg-default overflow-hidden flex flex-col">
    <div class="px-4 py-3 border-b border-default bg-elevated">
      <div class="text-xs text-muted">From: L'Oréal · To: Ayşe</div>
      <!-- The subject line and the body area are each one place: a double-click anywhere edits it. -->
      <div class="font-semibold text-highlighted cursor-text select-none" title="Double-click (or Enter) to edit" tabindex="0" role="button" aria-label="Edit the subject" @dblclick="$emit('edit', 'email_subject')" @keydown.enter.prevent="$emit('edit', 'email_subject')">
        <slot name="subject">
          <span>
            <template v-for="(part, i) in subject" :key="i"><span :class="{ 'text-primary': part.name }">{{ part.text }}</span></template>
          </span>
        </slot>
      </div>
    </div>
    <div class="flex-1 min-h-0 px-4 py-3 text-sm whitespace-pre-wrap overflow-auto cursor-text select-none" :class="{ 'min-h-32': writing }"
      title="Double-click (or Enter) to edit" tabindex="0" role="button" aria-label="Edit the body" @dblclick="$emit('edit', 'email_body')" @keydown.enter.prevent="$emit('edit', 'email_body')">
      <slot name="body">
        <span>
          <template v-for="(part, i) in body" :key="i"><span :class="{ 'text-primary font-medium': part.name }">{{ part.text }}</span></template>
        </span>
      </slot>
      <span v-if="writing" class="animate-pulse">▍</span>
      <span v-else class="text-muted">{{ footerShown }}</span>
    </div>
  </div>
</template>
