<script setup lang="ts">
// A chat box, the way chat tools draw it: one rounded line with the round send button inside on
// the right; when the text needs more than one line the box grows and morphs, the text on top and
// the button under it on the right. Enter sends, Shift+Enter starts a new line.
import { computed, nextTick, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{ placeholder?: string; busy?: boolean; maxlength?: number }>(), { maxlength: 2000 })
const model = defineModel<string>({ required: true })
const emit = defineEmits<{ submit: [] }>()
const area = ref<HTMLTextAreaElement>()
const multiline = ref(false)

// The textarea follows its text's height; more than one line morphs the box.
// Once morphed, it stays until the text is clearly shorter than when it morphed (the wider box
// would otherwise fit it on one line again and flip back and forth).
let morphedAt = 0
function fit(): void {
  const el = area.value
  if (!el) return
  el.style.height = 'auto'
  const style = getComputedStyle(el)
  const oneLine = parseFloat(style.lineHeight) + parseFloat(style.paddingTop) + parseFloat(style.paddingBottom)
  const wraps = model.value !== '' && el.scrollHeight > oneLine * 1.4
  if (!multiline.value && (wraps || model.value.includes('\n'))) morphedAt = model.value.length
  multiline.value = model.value.includes('\n') || wraps || (multiline.value && model.value.length > morphedAt * 0.9)
  el.style.height = `${Math.min(el.scrollHeight, 240)}px`
}
watch(model, () => nextTick(fit))
// After a morph the textarea's width changed: measure its height again, scrolled to the top.
watch(multiline, () => nextTick(() => {
  const el = area.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${Math.min(el.scrollHeight, 240)}px`
  el.scrollTop = 0
}))
onMounted(fit)

const ready = computed(() => model.value.trim() !== '' && !props.busy)
function onKey(e: KeyboardEvent): void {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    if (ready.value) emit('submit')
  }
}
defineExpose({ focus: () => area.value?.focus() })
</script>

<template>
  <div class="composer w-full bg-elevated ring ring-default focus-within:ring-primary/60 transition-[border-radius,box-shadow] duration-300 ease-out"
    :class="multiline ? 'rounded-3xl px-5 pt-4 pb-3 flex flex-col gap-2' : 'rounded-full ps-5 pe-2 py-2 flex items-center gap-2'">
    <textarea ref="area" v-model="model" rows="1" :maxlength="maxlength" :placeholder="placeholder"
      :class="multiline ? 'flex-none' : 'flex-1'"
      class="w-full resize-none bg-transparent outline-none text-base text-highlighted placeholder:text-dimmed leading-7 py-1"
      @keydown="onKey" />
    <div class="flex justify-end" :class="{ 'self-stretch': multiline }">
      <button type="button" :disabled="!ready" aria-label="Send"
        class="size-10 shrink-0 rounded-full grid place-items-center transition-all duration-200"
        :class="ready ? 'bg-primary text-inverted hover:scale-105' : 'bg-accented text-dimmed'"
        @click="emit('submit')">
        <UIcon :name="busy ? 'i-lucide-loader-circle' : 'i-lucide-arrow-up'" class="size-5" :class="{ 'animate-spin': busy }" />
      </button>
    </div>
  </div>
</template>
