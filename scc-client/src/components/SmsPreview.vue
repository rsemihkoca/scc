<script setup lang="ts">
// The SMS as a phone shows it (a phone's width, centred: it is read on a phone), with a sample name in {{first_name}} and the opt-out line.
import { computed } from 'vue'
import { fill } from '@/message'

// footer: the legal opt-out line the system adds (shown dimmed: nobody writes it).
// wide: across a whole row (a message thread, not a phone): the message page.
const props = defineProps<{ text: string; footer: string; writing?: boolean; wide?: boolean }>()
const shown = computed(() => fill(props.text))
// edit: a double-click on the text asks to edit it in place (the parent puts an editor in #text).
defineEmits<{ edit: [] }>()
</script>

<template>
  <div class="w-full bg-elevated flex flex-col overflow-hidden" :class="wide ? 'rounded-lg ring ring-default px-4 py-3' : 'rounded-[2rem] ring-4 ring-accented p-3'">
    <div class="text-center text-xs text-muted mb-3">L'Oréal · SMS</div>
    <div class="flex-1 min-h-0 overflow-auto flex flex-col justify-end">
      <!-- The whole bubble is the text's place: a double-click anywhere on it edits it. -->
      <div class="self-start max-w-[90%] cursor-text select-none rounded-2xl rounded-bl-sm bg-accented px-3 py-2 text-sm whitespace-pre-wrap text-highlighted"
        title="Double-click (or Enter) to edit" tabindex="0" role="button" aria-label="Edit the SMS"
        @dblclick="$emit('edit')" @keydown.enter.prevent="$emit('edit')">
        <slot name="text">
          <span>
            <template v-for="(part, i) in shown" :key="i"><span :class="{ 'text-primary font-medium': part.name }">{{ part.text }}</span></template>
          </span>
        </slot>
        <span v-if="writing" class="animate-pulse">▍</span>
        <span v-else class="text-muted">{{ footer }}</span>
      </div>
    </div>
  </div>
</template>
