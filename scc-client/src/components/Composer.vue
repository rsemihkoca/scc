<script setup lang="ts">
// A chat box on Nuxt UI's own (UChatPrompt, UChatPromptSubmit), drawn the way chat tools draw it:
// one rounded line with the round send button inside on the right; when the text needs more than
// one line the box morphs, the text on top and the button under it on the right. Enter sends,
// Shift+Enter starts a new line (UChatPrompt's own keys).
import { computed, nextTick, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{ placeholder?: string; busy?: boolean; maxlength?: number }>(), { maxlength: 2000 })
const model = defineModel<string>({ required: true })
const emit = defineEmits<{ submit: [] }>()
const prompt = ref<{ textareaRef?: HTMLTextAreaElement }>()
const multiline = ref(false)

// More than one line morphs the box. Whether the text fits one line is measured on a canvas with the
// textarea's font against the one-line box's width, not read back from the layout: the morph itself
// changes the layout, and reading it back made the box flicker between the two shapes.
const canvas = document.createElement('canvas').getContext('2d')
let lineWidth = 0
function measure(text: string): void {
  const el = prompt.value?.textareaRef
  if (!el || !canvas) return
  const style = getComputedStyle(el)
  // the width the text has on one line: the textarea minus its padding (the send button's room included)
  if (!multiline.value) lineWidth = el.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
  canvas.font = style.font
  multiline.value = text.includes('\n') || (lineWidth > 0 && canvas.measureText(text).width > lineWidth)
}
watch(model, measure, { flush: 'post' })
// A box that opens with text in it (going back to a brief) takes its shape at once.
onMounted(() => nextTick(() => measure(model.value)))

const status = computed(() => (props.busy ? 'submitted' : 'ready'))
function send(): void {
  if (!props.busy && model.value.trim() !== '') emit('submit')
}
</script>

<template>
  <UChatPrompt ref="prompt" v-model="model" :placeholder="placeholder" :maxlength="maxlength" :maxrows="8" variant="subtle"
    class="w-full" :class="multiline ? 'rounded-3xl' : 'rounded-full'"
    :ui="{ root: multiline ? 'px-2 pt-2 pb-2' : 'ps-3 pe-2 py-1.5', footer: 'justify-end', base: multiline ? '' : 'pe-12' }" @submit="send">
    <template v-if="!multiline" #trailing>
      <UChatPromptSubmit :status="status" color="primary" class="rounded-full" />
    </template>
    <template v-if="multiline" #footer>
      <UChatPromptSubmit :status="status" color="primary" class="rounded-full" />
    </template>
  </UChatPrompt>
</template>
