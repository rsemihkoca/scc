<script setup lang="ts">
// The sidebar's briefs, in the marketer's own order: a search (by #id or words), folders (open or
// closed), the briefs outside any folder, and on every row a "…" menu that a right-click opens too.
import { computed, nextTick, ref, watch } from 'vue'
import type { Entry } from '@/api'
import { useLibrary } from '@/library'
import { useBriefList } from '@/queries'

defineProps<{ openId: number }>()
const briefs = useBriefList()
const { folders, naming, briefMenu, folderMenu, commitName, action } = useLibrary()

// Search: "#61" or "61" finds the brief by id; words find it in the text.
const search = ref('')
const matches = (b: Entry): boolean => {
  const q = search.value.trim().toLowerCase()
  if (!q) return true
  const id = q.replace(/^#/, '')
  return /^\d+$/.test(id) ? String(b.id).startsWith(id) : b.text.toLowerCase().includes(q)
}
const shown = computed(() => (briefs.data.value ?? []).filter(matches))
const inFolder = (id: number): Entry[] => shown.value.filter((b) => b.folder_id === id)
const loose = computed(() => inFolder(0))
const visibleFolders = computed(() => (folders.data.value ?? []).filter((f) => !search.value.trim() || inFolder(f.id).length > 0))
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
const short = (text: string): string => (text.length > 60 ? text.slice(0, 60) + '…' : text)
const icon = { draft: 'i-lucide-file', clarifying: 'i-lucide-circle-help', audience_ready: 'i-lucide-users', rejected: 'i-lucide-ban' } as const
</script>

<template>
  <div class="flex flex-col gap-0.5 text-sm">
    <UInput v-model="search" icon="i-lucide-search" placeholder="Search: #id or words" size="sm" variant="soft" class="mb-1" />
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
      <div v-for="f in visibleFolders" :key="`f${f.id}`">
        <UContextMenu :items="folderMenu(f)">
          <div class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5 hover:bg-elevated/60 cursor-pointer" @click="toggle(f.id)">
            <UIcon :name="closed.has(f.id) ? 'i-lucide-folder' : 'i-lucide-folder-open'" class="size-4 text-muted shrink-0" />
            <UInput v-if="naming.kind === 'rename' && naming.id === f.id" ref="nameInput" v-model="name" size="xs" class="flex-1"
              :maxlength="60" @click.stop @keydown.enter="commitName(name)" @keydown.esc="naming = { kind: 'none' }" @blur="commitName(name)" />
            <span v-else class="flex-1 truncate font-medium">{{ f.name }}</span>
            <span class="text-xs text-dimmed">{{ inFolder(f.id).length }}</span>
            <UDropdownMenu :items="folderMenu(f)">
              <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
                aria-label="Folder actions" @click.stop />
            </UDropdownMenu>
          </div>
        </UContextMenu>
        <Transition name="fade">
          <TransitionGroup v-if="!closed.has(f.id)" name="list" tag="div" class="relative ps-4 flex flex-col gap-0.5">
            <p v-if="inFolder(f.id).length === 0" key="empty" class="px-2.5 py-1 text-xs text-dimmed">Empty</p>
            <UContextMenu v-for="b in inFolder(f.id)" :key="b.id" :items="briefMenu(b)">
              <RouterLink :to="`/briefs/${b.id}`" class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5 transition-colors"
                :class="b.id === openId ? 'bg-elevated text-primary' : 'hover:bg-elevated/60'" :title="b.text">
                <UIcon :name="icon[b.status]" class="size-4 shrink-0" :class="b.id === openId ? 'text-primary' : 'text-muted'" />
                <span class="text-xs text-dimmed tabular-nums shrink-0">#{{ b.id }}</span>
                <span class="flex-1 truncate">{{ short(b.text) }}</span>
                <UDropdownMenu :items="briefMenu(b)">
                  <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
                    aria-label="Brief actions" @click.prevent.stop />
                </UDropdownMenu>
              </RouterLink>
            </UContextMenu>
          </TransitionGroup>
        </Transition>
      </div>

      <UContextMenu v-for="b in loose" :key="b.id" :items="briefMenu(b)">
        <RouterLink :to="`/briefs/${b.id}`" class="group flex items-center gap-1.5 rounded-md px-2.5 py-1.5 transition-colors"
          :class="b.id === openId ? 'bg-elevated text-primary' : 'hover:bg-elevated/60'" :title="b.text">
          <UIcon :name="icon[b.status]" class="size-4 shrink-0" :class="b.id === openId ? 'text-primary' : 'text-muted'" />
          <span class="text-xs text-dimmed tabular-nums shrink-0">#{{ b.id }}</span>
          <span class="flex-1 truncate">{{ short(b.text) }}</span>
          <UDropdownMenu :items="briefMenu(b)">
            <UButton icon="i-lucide-ellipsis" size="xs" variant="ghost" color="neutral" class="opacity-0 group-hover:opacity-100"
              aria-label="Brief actions" @click.prevent.stop />
          </UDropdownMenu>
        </RouterLink>
      </UContextMenu>
    </TransitionGroup>
    <template v-if="briefs.isPending.value">
      <USkeleton v-for="i in 6" :key="i" class="h-7 mx-2.5 my-0.5" />
    </template>
    <p v-else-if="shown.length === 0" class="px-2.5 text-sm text-muted">{{ search ? 'No brief matches.' : 'No briefs yet.' }}</p>
    <p v-if="action.isError.value" class="px-2.5 text-xs text-error">{{ action.error.value?.message }}</p>
  </div>
</template>
