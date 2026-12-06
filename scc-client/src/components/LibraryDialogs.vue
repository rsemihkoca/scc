<script setup lang="ts">
// The one "are you sure?" of the library: deleting a brief or a folder.
import { errorText } from '@/api'
import { useLibrary } from '@/library'
import { briefParts } from '@/brief'
import { useBriefList } from '@/queries'

defineProps<{ openId: number }>()
const { deleting, action, confirmDelete } = useLibrary()
const briefs = useBriefList()
const inFolder = (id: number) => (briefs.data.value ?? []).filter((b) => b.folder_id === id).length
const short = (text: string): string => { const t = briefParts(text).said; return t.length > 60 ? t.slice(0, 60) + '…' : t }
</script>

<template>
  <UModal :open="deleting.kind !== 'none'" :title="deleting.kind === 'folder' ? 'Delete the folder?' : 'Delete the brief?'"
    @update:open="(o: boolean) => { if (!o) deleting = { kind: 'none' } }">
    <template #body>
      <p v-if="deleting.kind === 'brief'" class="text-sm">
        Brief #{{ deleting.entry.id }} “{{ short(deleting.entry.text) }}” leaves the list. Its plans, campaign and sends are kept for the record.
      </p>
      <p v-else-if="deleting.kind === 'folder'" class="text-sm">
        “{{ deleting.folder.name }}” is removed; its {{ inFolder(deleting.folder.id) }} briefs stay, outside any folder.
      </p>
      <p v-if="action.isError.value" class="text-sm text-error mt-2">{{ errorText(action.error.value) }}</p>
    </template>
    <template #footer>
      <div class="flex justify-end gap-2 w-full">
        <UButton label="Cancel" variant="ghost" color="neutral" @click="deleting = { kind: 'none' }" />
        <UButton label="Delete" color="error" :loading="action.isPending.value" @click="confirmDelete(openId)" />
      </div>
    </template>
  </UModal>
</template>
