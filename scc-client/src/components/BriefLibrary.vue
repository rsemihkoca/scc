<script setup lang="ts">
// The sidebar's briefs, in the marketer's own order: folders (open or closed), the briefs outside
// any folder, and on every row a "…" menu that a right-click opens too (move, rename, delete).
import { computed, nextTick, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { ContextMenuItem } from '@nuxt/ui'
import { api, errorText, type Entry, type Folder } from '@/api'
import { useBriefList, useFolders, useLibraryAction } from '@/queries'

const props = defineProps<{ openId: number }>()
const router = useRouter()
const briefs = useBriefList()
const folders = useFolders()
const action = useLibraryAction()
const run = (f: () => Promise<unknown>, then?: () => void) => {
  if (!action.isPending.value) action.mutate(f, { onSuccess: then })
}

const icon = { draft: 'i-lucide-file', clarifying: 'i-lucide-circle-help', audience_ready: 'i-lucide-users', rejected: 'i-lucide-ban' } as const
const inFolder = (id: number): Entry[] => (briefs.data.value ?? []).filter((b) => b.folder_id === id)
const loose = computed(() => inFolder(0))
const closed = ref<Set<number>>(new Set())
const toggle = (id: number) => { const s = new Set(closed.value); if (s.has(id)) s.delete(id); else s.add(id); closed.value = s }

// Naming: a new folder, or renaming one, happens in place.
type Naming = { kind: 'none' } | { kind: 'new' } | { kind: 'rename'; id: number }
const naming = ref<Naming>({ kind: 'none' })
const name = ref('')
const nameInput = ref<{ inputRef?: HTMLInputElement }>()
async function startNaming(n: Naming, current = ''): Promise<void> {
  naming.value = n
  name.value = current
  await nextTick()
  nameInput.value?.inputRef?.focus()
}
function commitName(): void {
  const n = naming.value
  const text = name.value.trim()
  naming.value = { kind: 'none' }
  if (!text) return
  if (n.kind === 'new') run(() => api.createFolder(text))
  if (n.kind === 'rename') run(() => api.renameFolder(n.id, text))
}

// Deleting asks once more, in a small dialog.
type Deleting = { kind: 'none' } | { kind: 'brief'; entry: Entry } | { kind: 'folder'; folder: Folder }
const deleting = ref<Deleting>({ kind: 'none' })
function confirmDelete(): void {
  const d = deleting.value
  if (d.kind === 'brief') {
    run(() => api.deleteBrief(d.entry.id), () => {
      deleting.value = { kind: 'none' }
      if (d.entry.id === props.openId) router.push('/')
    })
  } else if (d.kind === 'folder') {
    run(() => api.deleteFolder(d.folder.id), () => { deleting.value = { kind: 'none' } })
  }
}

const briefMenu = (b: Entry): ContextMenuItem[][] => [
  [{
    label: 'Move to', icon: 'i-lucide-folder-input',
    children: [
      ...(folders.data.value ?? []).filter((f) => f.id !== b.folder_id)
        .map((f) => ({ label: f.name, icon: 'i-lucide-folder', onSelect: () => run(() => api.moveBrief(b.id, f.id)) })),
      ...(b.folder_id ? [{ label: 'Out of the folder', icon: 'i-lucide-folder-minus', onSelect: () => run(() => api.moveBrief(b.id, 0)) }] : []),
      { label: 'New folder…', icon: 'i-lucide-folder-plus', onSelect: () => startNaming({ kind: 'new' }) },
    ],
  }],
  [{ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => { deleting.value = { kind: 'brief', entry: b } } }],
]
const folderMenu = (f: Folder): ContextMenuItem[][] => [
  [{ label: 'Rename', icon: 'i-lucide-pencil', onSelect: () => startNaming({ kind: 'rename', id: f.id }, f.name) }],
  [{ label: 'Delete folder', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => { deleting.value = { kind: 'folder', folder: f } } }],
]
const short = (text: string): string => (text.length > 44 ? text.slice(0, 44) + '…' : text)
</script>

<template>
  <div class="flex flex-col gap-0.5 text-sm">
    <div class="flex items-center justify-between px-2.5 py-1.5">
      <span class="text-xs font-semibold text-muted">Briefs</span>
      <UButton icon="i-lucide-folder-plus" size="xs" variant="ghost" color="neutral" aria-label="New folder"
        @click="startNaming({ kind: 'new' })" />
    </div>
    <UInput v-if="naming.kind === 'new'" ref="nameInput" v-model="name" size="xs" placeholder="Folder name" class="px-2"
      :maxlength="60" @keydown.enter="commitName" @keydown.esc="naming = { kind: 'none' }" @blur="commitName" />

    <template v-for="f in folders.data.value ?? []" :key="`f${f.id}`">
      <UContextMenu :items="folderMenu(f)">
        <div class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5 hover:bg-elevated/60 cursor-pointer" @click="toggle(f.id)">
          <UIcon :name="closed.has(f.id) ? 'i-lucide-folder' : 'i-lucide-folder-open'" class="size-4 text-muted shrink-0" />
          <UInput v-if="naming.kind === 'rename' && naming.id === f.id" ref="nameInput" v-model="name" size="xs" class="flex-1"
            :maxlength="60" @click.stop @keydown.enter="commitName" @keydown.esc="naming = { kind: 'none' }" @blur="commitName" />
          <span v-else class="flex-1 truncate font-medium">{{ f.name }}</span>
          <span class="text-xs text-dimmed">{{ inFolder(f.id).length }}</span>
          <UDropdownMenu :items="folderMenu(f)">
            <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
              aria-label="Folder actions" @click.stop />
          </UDropdownMenu>
        </div>
      </UContextMenu>
      <div v-if="!closed.has(f.id)" class="ps-4">
        <p v-if="inFolder(f.id).length === 0" class="px-2.5 py-1 text-xs text-dimmed">Empty</p>
        <UContextMenu v-for="b in inFolder(f.id)" :key="b.id" :items="briefMenu(b)">
          <RouterLink :to="`/briefs/${b.id}`" class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5"
            :class="b.id === openId ? 'bg-elevated text-primary' : 'hover:bg-elevated/60'">
            <UIcon :name="icon[b.status]" class="size-4 shrink-0" :class="b.id === openId ? 'text-primary' : 'text-muted'" />
            <span class="flex-1 truncate">{{ short(b.text) }}</span>
            <UDropdownMenu :items="briefMenu(b)">
              <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
                aria-label="Brief actions" @click.prevent.stop />
            </UDropdownMenu>
          </RouterLink>
        </UContextMenu>
      </div>
    </template>

    <UContextMenu v-for="b in loose" :key="b.id" :items="briefMenu(b)">
      <RouterLink :to="`/briefs/${b.id}`" class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5"
        :class="b.id === openId ? 'bg-elevated text-primary' : 'hover:bg-elevated/60'">
        <UIcon :name="icon[b.status]" class="size-4 shrink-0" :class="b.id === openId ? 'text-primary' : 'text-muted'" />
        <span class="flex-1 truncate">{{ short(b.text) }}</span>
        <UDropdownMenu :items="briefMenu(b)">
          <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
            aria-label="Brief actions" @click.prevent.stop />
        </UDropdownMenu>
      </RouterLink>
    </UContextMenu>
    <p v-if="briefs.data.value?.length === 0" class="px-2.5 text-sm text-muted">No briefs yet.</p>
    <p v-if="action.isError.value" class="px-2.5 text-xs text-error">{{ errorText(action.error.value) }}</p>

    <UModal :open="deleting.kind !== 'none'" :title="deleting.kind === 'folder' ? 'Delete the folder?' : 'Delete the brief?'"
      @update:open="(o: boolean) => { if (!o) deleting = { kind: 'none' } }">
      <template #body>
        <p v-if="deleting.kind === 'brief'" class="text-sm">
          “{{ short(deleting.entry.text) }}” leaves the list. Its plans, campaign and sends are kept for the record.
        </p>
        <p v-else-if="deleting.kind === 'folder'" class="text-sm">
          “{{ deleting.folder.name }}” is removed; its {{ inFolder(deleting.folder.id).length }} briefs stay, outside any folder.
        </p>
        <p v-if="action.isError.value" class="text-sm text-error mt-2">{{ errorText(action.error.value) }}</p>
      </template>
      <template #footer>
        <div class="flex justify-end gap-2 w-full">
          <UButton label="Cancel" variant="ghost" color="neutral" @click="deleting = { kind: 'none' }" />
          <UButton label="Delete" color="error" :loading="action.isPending.value" @click="confirmDelete" />
        </div>
      </template>
    </UModal>
  </div>
</template>
