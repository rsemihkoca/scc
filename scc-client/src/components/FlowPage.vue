<script setup lang="ts">
// One page of a brief's flow: the steps on top (sticky), then its content. The brief's id is on
// the bar above (App.vue).
import { computed } from 'vue'
import type { BriefView } from '@/api'
import { useFlowSteps } from '@/steps'
import Steps from '@/components/Steps.vue'

const props = defineProps<{ view: BriefView }>()
const { steps, step, campaign } = useFlowSteps(computed(() => props.view))
</script>

<template>
  <div class="flex flex-col gap-4">
    <Steps :steps="steps" :current="step" :brief-id="view.brief.id" />
    <span id="step-brief" class="scroll-mt-24" />
    <slot :campaign="campaign" />
  </div>
</template>
