<script setup lang="ts">
// The AI at work: a soft sphere whose colours drift while it thinks (busy) and rest when it is
// done. Pure CSS (gradients, blur, keyframes); stills for people who ask for less motion.
withDefaults(defineProps<{ busy?: boolean; size?: number }>(), { busy: false, size: 40 })
</script>

<template>
  <span class="ai-orb" :class="{ busy }" :style="{ width: `${size}px`, height: `${size}px` }" role="img"
    :aria-label="busy ? 'The AI is working' : 'AI'">
    <span class="core" />
    <span class="glint" />
  </span>
</template>

<style scoped>
.ai-orb {
  position: relative; display: inline-block; flex-shrink: 0; border-radius: 9999px;
  box-shadow: inset 0 0 0 1px color-mix(in oklab, white 18%, transparent), 0 0 18px -6px #f4482b;
}
.core {
  position: absolute; inset: 8%; border-radius: 46% 54% 52% 48% / 50% 46% 54% 50%;
  background:
    radial-gradient(circle at 30% 30%, #ff8a65 0%, transparent 55%),
    radial-gradient(circle at 70% 75%, #4edcce 0%, transparent 50%),
    radial-gradient(circle at 50% 50%, #e92e2f 0%, #8e1b2c 70%);
  filter: blur(0.5px) saturate(1.1);
}
.glint {
  position: absolute; top: 16%; left: 22%; width: 26%; height: 18%; border-radius: 9999px;
  background: radial-gradient(closest-side, rgba(255, 255, 255, 0.8), transparent); filter: blur(1px);
}
.busy .core { animation: morph 3.2s ease-in-out infinite, spin 7s linear infinite; }
.busy { animation: breathe 2.4s ease-in-out infinite; }
@keyframes morph {
  0%, 100% { border-radius: 46% 54% 52% 48% / 50% 46% 54% 50%; }
  33% { border-radius: 58% 42% 40% 60% / 44% 58% 42% 56%; }
  66% { border-radius: 40% 60% 56% 44% / 58% 40% 60% 42%; }
}
@keyframes spin { to { transform: rotate(360deg); } }
@keyframes breathe {
  0%, 100% { box-shadow: inset 0 0 0 1px color-mix(in oklab, white 18%, transparent), 0 0 14px -6px #f4482b; }
  50% { box-shadow: inset 0 0 0 1px color-mix(in oklab, white 28%, transparent), 0 0 26px -4px #4edcce; }
}
@media (prefers-reduced-motion: reduce) { .busy, .busy .core { animation: none; } }
</style>
