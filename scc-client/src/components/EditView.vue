<script setup lang="ts">
// Back to the first step of a brief: the box it was written in, with the marketer's words and the
// answers given since. Changing and sending it plans a new brief from there.
import { computed } from 'vue'
import type { BriefView } from '@/api'
import { briefParts } from '@/brief'
import { useOverview } from '@/queries'
import NewBrief from '@/components/NewBrief.vue'

const props = defineProps<{ view: BriefView }>()
const overview = useOverview()
const parts = computed(() => briefParts(props.view.brief.text))
</script>

<template>
  <NewBrief :overview="overview.data.value" :initial="parts.said" :answered="parts.clarified" />
</template>
