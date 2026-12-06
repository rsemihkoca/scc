<script setup lang="ts">
// Something is being worked on: four dots that light one after another, what is being done, and
// for how long (seconds since it started). Used for every wait: planning, counting, writing.
import { onBeforeUnmount, ref } from 'vue'

defineProps<{ label: string }>()
const started = Date.now()
const seconds = ref(0)
const tick = setInterval(() => { seconds.value = Math.floor((Date.now() - started) / 1000) }, 1000)
onBeforeUnmount(() => clearInterval(tick))
</script>

<template>
  <span class="inline-flex items-center gap-2.5 text-sm" role="status" :aria-label="label">
    <span class="dots grid grid-cols-2 gap-[3px]" aria-hidden="true">
      <span v-for="i in 4" :key="i" class="size-[5px] rounded-full bg-primary" :style="{ animationDelay: `${[0, 1, 3, 2][i - 1]! * 0.18}s` }" />
    </span>
    <span class="text-highlighted">{{ label }}</span>
    <span class="text-muted tabular-nums">{{ seconds }}s</span>
  </span>
</template>

<style scoped>
.dots > span { animation: blink 0.72s ease-in-out infinite; opacity: 0.25; }
@keyframes blink { 0%, 100% { opacity: 0.25; transform: scale(0.85); } 30% { opacity: 1; transform: scale(1); } }
@media (prefers-reduced-motion: reduce) { .dots > span { animation: none; opacity: 0.7; } }
</style>
