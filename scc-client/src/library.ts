// The actions on a brief or a folder, one source for every place that offers them (the sidebar's
// "…" and right-click, the brief's own "…" on top): share, move, rename, delete. Deleting asks
// once more in one dialog (LibraryDialogs.vue).
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import type { ContextMenuItem } from '@nuxt/ui'
import { api, type Entry, type Folder } from '@/api'
import { useFolders, useLibraryAction } from '@/queries'
import { briefParts } from '@/brief'

export type Deleting = { kind: 'none' } | { kind: 'brief'; entry: Pick<Entry, 'id' | 'text'> } | { kind: 'folder'; folder: Folder }
const deleting = ref<Deleting>({ kind: 'none' })

// Naming a folder (new or rename) happens in the sidebar, in place.
export type Naming = { kind: 'none' } | { kind: 'new' } | { kind: 'rename'; id: number; name: string }
const naming = ref<Naming>({ kind: 'none' })

export function useLibrary() {
  const router = useRouter()
  const folders = useFolders()
  const action = useLibraryAction()
  const toast = useToast()
  const run = (f: () => Promise<unknown>, then?: () => void) => {
    if (!action.isPending.value) action.mutate(f, { onSuccess: then })
  }

  // Share: the brief's link, copied (one link opens the brief and its whole flow).
  async function share(b: Pick<Entry, 'uid'>): Promise<void> {
    const url = `${location.origin}/briefs/${b.uid}`
    await navigator.clipboard.writeText(url)
    toast.add({ title: 'Link to the brief copied', description: url, icon: 'i-lucide-link', color: 'success' })
  }

  // Start over: a new brief, its box filled with this brief's own words (not what clarification
  // added), to change and send again. The old brief stays as it is.
  function startOver(text: string): void {
    router.push({ name: 'new', query: { text: briefParts(text).said } })
  }

  // Copy id: the brief's public id, to find it anywhere (Grafana, logs, the dossier).
  async function copyId(uid: string): Promise<void> {
    await navigator.clipboard.writeText(uid)
    toast.add({ title: 'Brief id copied', description: uid, icon: 'i-lucide-copy', color: 'success' })
  }

  const briefMenu = (b: Pick<Entry, 'id' | 'uid' | 'text' | 'folder_id'>): ContextMenuItem[][] => [
    [{ label: 'Start over from this brief', icon: 'i-lucide-rotate-ccw', onSelect: () => startOver(b.text) }],
    [{ label: 'Share', icon: 'i-lucide-share', onSelect: () => share(b) },
      { label: 'Copy id', icon: 'i-lucide-copy', onSelect: () => copyId(b.uid) }],
    [{
      label: 'Move to', icon: 'i-lucide-folder-input',
      children: [
        ...(folders.data.value ?? []).filter((f) => f.id !== b.folder_id)
          .map((f) => ({ label: f.name, icon: 'i-lucide-folder', onSelect: () => run(() => api.moveBrief(b.id, f.id)) })),
        ...(b.folder_id ? [{ label: 'Out of the folder', icon: 'i-lucide-folder-minus', onSelect: () => run(() => api.moveBrief(b.id, 0)) }] : []),
        { label: 'New folder…', icon: 'i-lucide-folder-plus', onSelect: () => { naming.value = { kind: 'new' } } },
      ],
    }],
    [{ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => { deleting.value = { kind: 'brief', entry: b } } }],
  ]

  const folderMenu = (f: Folder): ContextMenuItem[][] => [
    [{ label: 'Rename', icon: 'i-lucide-pencil', onSelect: () => { naming.value = { kind: 'rename', id: f.id, name: f.name } } }],
    [{ label: 'Delete folder', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => { deleting.value = { kind: 'folder', folder: f } } }],
  ]

  function commitName(text: string): void {
    const n = naming.value
    naming.value = { kind: 'none' }
    if (!text.trim()) return
    if (n.kind === 'new') run(() => api.createFolder(text.trim()))
    if (n.kind === 'rename') run(() => api.renameFolder(n.id, text.trim()))
  }

  function confirmDelete(openId: number): void {
    const d = deleting.value
    if (d.kind === 'brief') {
      run(() => api.deleteBrief(d.entry.id), () => {
        deleting.value = { kind: 'none' }
        if (d.entry.id === openId) router.push('/')
      })
    } else if (d.kind === 'folder') {
      run(() => api.deleteFolder(d.folder.id), () => { deleting.value = { kind: 'none' } })
    }
  }

  return { folders, action, deleting, naming, briefMenu, folderMenu, commitName, confirmDelete, share, copyId, startOver }
}
