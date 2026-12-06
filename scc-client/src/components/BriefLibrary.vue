<script setup lang="ts">
// The sidebar's briefs, in the marketer's own order: a search (by #id or words), folders (open or
// closed), the briefs outside any folder, and on every row a "…" menu that a right-click opens too.
import { computed, nextTick, ref, watch } from 'vue'
import type { Entry, Folder } from '@/api'
import { useLibrary } from '@/library'
import { briefParts } from '@/brief'
import { useUnread } from '@/unread'
import { useBriefList } from '@/queries'

defineProps<{ openId: number }>() // the open brief's internal id, 0 if none
const briefs = useBriefList()
const { isUnread, count } = useUnread()
watch(count, (n, before) => { if (n > before) briefs.refetch() }) // an answer arrived: statuses changed
const { folders, naming, briefMenu, folderMenu, commitName, action, moveTo } = useLibrary()

// Drag and drop: a brief row can be dropped on any folder ("No folder" included). The folder under
// it lights up; the row moves with the list's own transition once the move is saved.
const dragging = ref<Entry | undefined>()
const over = ref<number | undefined>()
function dragStart(e: DragEvent, b: Entry): void {
  dragging.value = b
  e.dataTransfer?.setData('text/plain', b.uid)
  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
}
function dragEnd(): void { dragging.value = undefined; over.value = undefined }
// The brief moved is the one this drag carries (its uid in the drag's data), never a leftover from
// a drag that ended somewhere else.
function drop(e: DragEvent, folderId: number): void {
  const uid = e.dataTransfer?.getData('text/plain')
  const b = (briefs.data.value ?? []).find((x) => x.uid === uid)
  dragEnd()
  if (b && b.folder_id !== folderId) {
    closed.value.delete(folderId) // open where it went
    moveTo(b.id, folderId)
  }
}

// Search (the sidebar's search box): the start of a brief's id (6b1268b1…) or words of its text.
const search = defineModel<string>('search', { required: true })
const matches = (b: Entry): boolean => {
  const q = search.value.trim().toLowerCase()
  if (!q) return true
  return b.uid.startsWith(q.replace(/^#/, '')) || b.text.toLowerCase().includes(q)
}
const shown = computed(() => (briefs.data.value ?? []).filter(matches))
const inFolder = (id: number): Entry[] => shown.value.filter((b) => b.folder_id === id)
// Every brief is in a folder: the marketer's own, then "No folder" (id 0) for the rest. While
// searching, only folders with a match show.
const groups = computed(() => [
  ...(folders.data.value ?? []).map((f) => ({ id: f.id, name: f.name, folder: f as Folder | undefined })),
  { id: 0, name: 'No folder', folder: undefined as Folder | undefined },
].filter((g) => !search.value.trim() || inFolder(g.id).length > 0))
const closed = ref<Set<number>>(new Set())
const toggle = (id: number) => { const s = new Set(closed.value); if (s.has(id)) s.delete(id); else s.add(id); closed.value = s }

// Naming a folder, in place: the input takes the focus when it appears.
const name = ref('')
const nameInput = ref<{ inputRef?: HTMLInputElement } | { inputRef?: HTMLInputElement }[]>()
watch(naming, async (n) => {
  if (n.kind === 'none') return
  name.value = n.kind === 'rename' ? n.name : ''
  await nextTick()
  const el = Array.isArray(nameInput.value) ? nameInput.value[0] : nameInput.value
  el?.inputRef?.focus()
})
// The marketer's own words only: what clarification added is not part of the name.
const short = (text: string): string => { const t = briefParts(text).said; return t.length > 60 ? t.slice(0, 60) + '…' : t }
const icon = { draft: 'i-lucide-file', clarifying: 'i-lucide-circle-help', audience_ready: 'i-lucide-users', rejected: 'i-lucide-ban' } as const
</script>

<template>
  <div class="flex flex-col gap-0.5 text-sm">
    <div class="flex items-center justify-between px-2.5 py-1.5">
      <span class="text-xs font-semibold text-muted">Briefs</span>
      <UButton icon="i-lucide-folder-plus" size="xs" variant="ghost" color="neutral" aria-label="New folder"
        @click="naming = { kind: 'new' }" />
    </div>
    <Transition name="fade">
      <UInput v-if="naming.kind === 'new'" ref="nameInput" v-model="name" size="xs" placeholder="Folder name" class="px-2"
        :maxlength="60" @keydown.enter="commitName(name)" @keydown.esc="naming = { kind: 'none' }" @blur="commitName(name)" />
    </Transition>

    <TransitionGroup name="list" tag="div" class="relative flex flex-col gap-0.5">
      <div v-for="g in groups" :key="`f${g.id}`">
        <UContextMenu :items="g.folder ? folderMenu(g.folder) : []" :disabled="!g.folder">
          <div class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5 hover:bg-elevated/60 cursor-pointer transition-all duration-200"
            :class="over === g.id && dragging && dragging.folder_id !== g.id ? 'bg-primary/15 ring-1 ring-primary scale-[1.02]' : ''"
            @click="toggle(g.id)" @dragover.prevent="over = g.id" @dragleave="over = over === g.id ? undefined : over" @drop.prevent="drop($event, g.id)">
            <UIcon :name="closed.has(g.id) ? 'i-lucide-folder' : 'i-lucide-folder-open'" class="size-4 text-muted shrink-0" />
            <UInput v-if="g.folder && naming.kind === 'rename' && naming.id === g.id" ref="nameInput" v-model="name" size="xs" class="flex-1"
              :maxlength="60" @click.stop @keydown.enter="commitName(name)" @keydown.esc="naming = { kind: 'none' }" @blur="commitName(name)" />
            <span v-else class="flex-1 truncate font-medium" :class="{ 'text-muted': !g.folder }">{{ g.name }}</span>
            <span class="text-xs text-dimmed">{{ inFolder(g.id).length }}</span>
            <UDropdownMenu v-if="g.folder" :items="folderMenu(g.folder)">
              <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
                aria-label="Folder actions" @click.stop />
            </UDropdownMenu>
          </div>
        </UContextMenu>
        <Transition name="fade">
          <TransitionGroup v-if="!closed.has(g.id)" name="list" tag="div" class="relative ps-4 flex flex-col gap-0.5">
            <p v-if="inFolder(g.id).length === 0" key="empty" class="px-2.5 py-1 text-xs text-dimmed">Empty</p>
            <UContextMenu v-for="b in inFolder(g.id)" :key="b.id" :items="briefMenu(b)">
              <RouterLink :to="`/briefs/${b.uid}`" draggable="true" class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5 transition-all duration-200"
                :style="dragging?.id === b.id ? 'opacity: 0.4' : ''"
                @dragstart="dragStart($event, b)" @dragend="dragEnd"
                :class="b.id === openId ? 'bg-elevated text-primary' : 'hover:bg-elevated/60'" :title="b.text">
                <UIcon :name="icon[b.status]" class="size-4 shrink-0" :class="b.id === openId ? 'text-primary' : 'text-muted'" />
                <span class="flex-1 truncate" :class="{ 'font-semibold text-highlighted': isUnread(b.uid) }">{{ short(b.text) }}</span>
                <span v-if="isUnread(b.uid)" class="size-2 rounded-full bg-primary shrink-0" aria-label="new answer" />
                <UDropdownMenu :items="briefMenu(b)">
                  <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
                    aria-label="Brief actions" @click.prevent.stop />
                </UDropdownMenu>
              </RouterLink>
            </UContextMenu>
          </TransitionGroup>
        </Transition>
      </div>
    </TransitionGroup>
    <template v-if="briefs.isPending.value">
      <USkeleton v-for="i in 6" :key="i" class="h-7 mx-2.5 my-0.5" />
    </template>
    <p v-else-if="shown.length === 0" class="px-2.5 text-sm text-muted">{{ search ? 'No brief matches.' : 'No briefs yet.' }}</p>
    <p v-if="action.isError.value" class="px-2.5 text-xs text-error">{{ action.error.value?.message }}</p>
  </div>
</template>
