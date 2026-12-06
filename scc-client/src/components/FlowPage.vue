<script setup lang="ts">
// One page of a brief's flow. The brief's id and the steps are on the top bar (App.vue).
import { computed } from 'vue'
import type { BriefView } from '@/api'
import { useFlowSteps } from '@/steps'

const props = defineProps<{ view: BriefView }>()
const { campaign } = useFlowSteps(computed(() => props.view))
</script>

<template>
  <div class="flex flex-col gap-4">
    <span id="step-brief" class="scroll-mt-24" />
    <slot :campaign="campaign" />
  </div>
</template>
