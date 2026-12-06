<script setup lang="ts">
// Back to the first step of a brief: the box it was written in, filled with the brief as it stands
// now (a clarified brief as rewritten, its answers in place; otherwise with the answers listed under
// it). Changing and sending it plans a new brief from there.
import { computed } from 'vue'
import type { BriefView } from '@/api'
import { briefParts, versionText } from '@/brief'
import { useOverview } from '@/queries'
import NewBrief from '@/components/NewBrief.vue'

const props = defineProps<{ view: BriefView }>()
const overview = useOverview()
const parts = computed(() => briefParts(props.view.brief.text))
const current = computed(() => props.view.versions.at(-1))
// Rewritten: the text says it all. Not rewritten (older briefs): the words, with the answers under them.
const initial = computed(() => (current.value?.restated ? versionText(current.value) : parts.value.said))
const answered = computed(() => (current.value?.restated ? [] : parts.value.clarified))
</script>

<template>
  <NewBrief :overview="overview.data.value" :initial="initial" :answered="answered" />
</template>
