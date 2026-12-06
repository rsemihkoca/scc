// Briefs whose answer came while the marketer was elsewhere, like an unread chat: a brief being
// planned is watched; if its plan finishes while another page is open, it is marked unread (a
// purple dot in the sidebar) until it is opened. Kept in localStorage, so a reload keeps it.
import { reactive, watch } from 'vue'
import { api, ApiError } from '@/api'

const load = (key: string): string[] => {
  try { return JSON.parse(localStorage.getItem(key) ?? '[]') as string[] } catch { return [] }
}
const watched = reactive(new Set<string>(load('scc.watched')))
const unread = reactive(new Set<string>(load('scc.unread')))
watch(watched, () => localStorage.setItem('scc.watched', JSON.stringify([...watched])), { deep: true })
watch(unread, () => localStorage.setItem('scc.unread', JSON.stringify([...unread])), { deep: true })

let open = ''
let timer: ReturnType<typeof setInterval> | undefined

// Every few seconds, the watched briefs that are not on screen: done planning → unread.
async function poll(): Promise<void> {
  for (const uid of [...watched]) {
    if (uid === open) continue
    try {
      const v = await api.briefByUid(uid)
      if (v.plan.outcome.status !== 'planning') {
        watched.delete(uid)
        unread.add(uid)
      }
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) watched.delete(uid) // gone (deleted): nothing to tell
    }
  }
}

export function useUnread() {
  if (!timer) timer = setInterval(poll, 3000)
  return {
    isUnread: (uid: string) => unread.has(uid),
    count: () => unread.size, // grows when an answer arrives: the list refreshes its statuses then
    // Called with the brief on screen: it is read; and watched while it is still planning.
    seen(uid: string, planning: boolean): void {
      open = uid
      unread.delete(uid)
      if (planning) watched.add(uid)
      else watched.delete(uid)
    },
  }
}
