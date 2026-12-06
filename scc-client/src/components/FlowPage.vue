<script setup lang="ts">
// One page of a brief's flow: the steps on top (sticky), the page's title, then its content.
import { computed } from 'vue'
import type { BriefView } from '@/api'
import { useFlowSteps } from '@/steps'
import Steps from '@/components/Steps.vue'

const props = defineProps<{ view: BriefView; title: string }>()
const { steps, step, campaign } = useFlowSteps(computed(() => props.view))
</script>

<template>
  <div class="flex flex-col gap-4">
    <Steps :steps="steps" :current="step" :brief-id="view.brief.id" />
    <h1 id="step-brief" class="text-xl font-bold text-highlighted truncate scroll-mt-24">{{ title }}</h1>
    <slot :campaign="campaign" />
  </div>
</template>
