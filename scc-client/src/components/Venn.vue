<script setup lang="ts">
// Two overlapping circles, SMS on the left and email on the right, with one region lit: only SMS,
// only email, both, or everyone reachable. It says at a glance which part of the audience a
// number is about.
export type Region = 'sms' | 'email' | 'both' | 'all'
// whole: the channel's full circle (a brief on one channel: everyone on it, overlap included).
defineProps<{ region: Region; whole?: boolean }>()
const uid = Math.random().toString(36).slice(2) // ids for this instance's clip paths
</script>

<template>
  <svg viewBox="0 0 48 32" class="w-12 h-8" role="img" :aria-label="`Venn: ${region}`">
    <defs>
      <clipPath :id="`l${uid}`"><circle cx="18" cy="16" r="12" /></clipPath>
      <clipPath :id="`r${uid}`"><circle cx="30" cy="16" r="12" /></clipPath>
      <mask :id="`nl${uid}`"><rect width="48" height="32" fill="white" /><circle cx="18" cy="16" r="12" fill="black" /></mask>
      <mask :id="`nr${uid}`"><rect width="48" height="32" fill="white" /><circle cx="30" cy="16" r="12" fill="black" /></mask>
    </defs>
    <g class="fill-primary">
      <circle v-if="region === 'all'" cx="18" cy="16" r="12" />
      <circle v-if="region === 'all'" cx="30" cy="16" r="12" />
      <circle v-if="region === 'sms'" cx="18" cy="16" r="12" :mask="whole ? undefined : `url(#nr${uid})`" />
      <circle v-if="region === 'email'" cx="30" cy="16" r="12" :mask="whole ? undefined : `url(#nl${uid})`" />
      <circle v-if="region === 'both'" cx="30" cy="16" r="12" :clip-path="`url(#l${uid})`" />
    </g>
    <g fill="none" class="stroke-(--ui-text-muted)" stroke-width="1.25">
      <circle cx="18" cy="16" r="12" /><circle cx="30" cy="16" r="12" />
    </g>
  </svg>
</template>
