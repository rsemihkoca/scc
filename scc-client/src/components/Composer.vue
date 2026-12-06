<script setup lang="ts">
// A chat box on Nuxt UI's own (UChatPrompt, UChatPromptSubmit), drawn the way chat tools draw it:
// one rounded line with the round send button inside on the right; when the text needs more than
// one line the box morphs, the text on top and the button under it on the right. Enter sends,
// Shift+Enter starts a new line (UChatPrompt's own keys).
import { computed, nextTick, ref, watch } from 'vue'

const props = withDefaults(defineProps<{ placeholder?: string; busy?: boolean; maxlength?: number }>(), { maxlength: 2000 })
const model = defineModel<string>({ required: true })
const emit = defineEmits<{ submit: [] }>()
const prompt = ref<{ textareaRef?: HTMLTextAreaElement }>()
const multiline = ref(false)

// More than one line morphs the box; once morphed it stays until the text is clearly shorter
// (the wider box would otherwise fit it again and flip back and forth).
let morphedAt = 0
watch(model, () => nextTick(() => {
  const el = prompt.value?.textareaRef
  if (!el) return
  const style = getComputedStyle(el)
  const oneLine = parseFloat(style.lineHeight) + parseFloat(style.paddingTop) + parseFloat(style.paddingBottom)
  const wraps = model.value !== '' && el.scrollHeight > oneLine * 1.4
  if (!multiline.value && (wraps || model.value.includes('\n'))) morphedAt = model.value.length
  multiline.value = model.value.includes('\n') || wraps || (multiline.value && model.value.length > morphedAt * 0.9)
}))

const status = computed(() => (props.busy ? 'submitted' : 'ready'))
function send(): void {
  if (!props.busy && model.value.trim() !== '') emit('submit')
}
</script>

<template>
  <UChatPrompt ref="prompt" v-model="model" :placeholder="placeholder" :maxlength="maxlength" :maxrows="8" variant="subtle"
    class="w-full transition-[border-radius] duration-300 ease-out" :class="multiline ? 'rounded-3xl' : 'rounded-full'"
    :ui="{ root: multiline ? 'px-2 pt-2 pb-2' : 'ps-3 pe-2 py-1.5', footer: 'justify-end' }" @submit="send">
    <template v-if="!multiline" #trailing>
      <UChatPromptSubmit :status="status" color="primary" class="rounded-full" />
    </template>
    <template v-if="multiline" #footer>
      <UChatPromptSubmit :status="status" color="primary" class="rounded-full" />
    </template>
  </UChatPrompt>
</template>
