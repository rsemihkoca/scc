// Server state, through TanStack Query: one cache keyed by what it holds. Loading, polling, retries
// and refreshing after a change are the library's; this file only says which data and when.
import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { api, ApiError, type BriefView } from './api'

export const keys = {
  overview: ['overview'] as const,
  briefs: ['briefs'] as const,
  brief: (id: number) => ['brief', id] as const,
}

export const useOverview = () => useQuery({ queryKey: keys.overview, queryFn: api.overview, staleTime: Infinity })

export const useBriefList = () => useQuery({ queryKey: keys.briefs, queryFn: api.briefs })

// One brief. While a version is being planned (here, in another tab, by another marketer) it is
// polled every 2 s; a failed poll is retried with backoff (the service may be restarting).
export function useBrief(id: Ref<number>) {
  return useQuery({
    queryKey: computed(() => keys.brief(id.value)),
    queryFn: () => api.brief(id.value),
    enabled: computed(() => id.value > 0),
    refetchInterval: (q) => (q.state.data?.plan.outcome.status === 'planning' ? 2000 : false),
    retry: 5,
    retryDelay: (n) => Math.min(1000 * 2 ** n, 15000),
  })
}

// An action that returns a brief (create, answer, retry, undo): the result goes into the cache and
// the list refreshes. A 409 means someone else acted first: the brief is reloaded.
export function useBriefAction() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (action: () => Promise<BriefView>) => action(),
    onSuccess: (v) => {
      qc.setQueryData(keys.brief(v.brief.id), v)
      qc.invalidateQueries({ queryKey: keys.briefs })
    },
    onError: (e) => {
      if (e instanceof ApiError && e.status === 409) qc.invalidateQueries({ queryKey: ['brief'] })
    },
  })
}
