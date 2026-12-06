// Server state, through TanStack Query: one cache keyed by what it holds. Loading, polling, retries
// and refreshing after a change are the library's; this file only says which data and when.
import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { api, ApiError, type BriefView, type CampaignDetails } from '@/api'

export const keys = {
  overview: ['overview'] as const,
  briefs: ['briefs'] as const,
  folders: ['folders'] as const,
  brief: (uid: string) => ['brief', uid] as const,
  campaign: (briefId: number) => ['campaign', briefId] as const,
  review: (campaignId: number, version: number) => ['review', campaignId, version] as const,
}

// A brief's campaign, or none yet (a 404 is an answer here, not an error).
export type CampaignState = { kind: 'none' } | { kind: 'some'; value: CampaignDetails }

// A draft is read again every 5 s: another marketer's saved version shows here (CampaignPanel
// keeps typing that is not saved yet and asks).
export function useCampaign(briefId: Ref<number>) {
  return useQuery({
    queryKey: computed(() => keys.campaign(briefId.value)),
    enabled: computed(() => briefId.value > 0),
    refetchInterval: (q) => (q.state.data?.kind === 'some' && q.state.data.value.campaign.status === 'draft' ? 5000 : false),
    queryFn: async (): Promise<CampaignState> => {
      try {
        return { kind: 'some', value: await api.briefCampaign(briefId.value) }
      } catch (e) {
        if (e instanceof ApiError && e.status === 404) return { kind: 'none' }
        throw e
      }
    },
  })
}

// What approval would freeze, counted now; only while the campaign is a draft with messages.
export function useReview(c: Ref<CampaignDetails>) {
  return useQuery({
    queryKey: computed(() => keys.review(c.value.campaign.id, c.value.campaign.message_version)),
    queryFn: () => api.review(c.value.campaign.id),
    enabled: computed(() => c.value.campaign.status === 'draft' && c.value.campaign.message_version > 0 &&
      c.value.problems.every((p) => p.kind === 'too_long')),
  })
}

// An action that returns a campaign (create, edit, approve): the result goes into the cache.
export function useCampaignAction(briefId: Ref<number>) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (action: () => Promise<CampaignDetails>) => action(),
    onSuccess: (v) => {
      const next: CampaignState = { kind: 'some', value: v }
      qc.setQueryData(keys.campaign(briefId.value), next)
    },
    onError: (e) => {
      if (e instanceof ApiError && e.status === 409) {
        qc.invalidateQueries({ queryKey: keys.campaign(briefId.value) })
        qc.invalidateQueries({ queryKey: ['review'] }) // a new warning to accept appears
      }
    },
  })
}

export const useOverview = () => useQuery({ queryKey: keys.overview, queryFn: api.overview, staleTime: Infinity })

export const useBriefList = () => useQuery({ queryKey: keys.briefs, queryFn: api.briefs })
export const useFolders = () => useQuery({ queryKey: keys.folders, queryFn: api.folders })

// Folders, moves and deletes: one at a time; the list and the folders are read again after each.
export function useLibraryAction() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (action: () => Promise<unknown>) => action(),
    onSettled: () => Promise.all([qc.invalidateQueries({ queryKey: keys.briefs }), qc.invalidateQueries({ queryKey: keys.folders })]),
  })
}

// One brief. While a version is being planned (here, in another tab, by another marketer) it is
// polled every 2 s; a failed poll is retried with backoff (the service may be restarting).
// uid: the brief's public id (UUID), as the URL has it; "" when none is open.
export function useBrief(uid: Ref<string>) {
  return useQuery({
    queryKey: computed(() => keys.brief(uid.value)),
    queryFn: () => api.briefByUid(uid.value),
    enabled: computed(() => uid.value !== ''),
    refetchInterval: (q) => (q.state.data?.plan.outcome.status === 'planning' ? 2000 : false),
    retry: (n, e) => !(e instanceof ApiError && e.status < 500) && n < 5, // a 404 is an answer: shown at once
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
      qc.setQueryData(keys.brief(v.brief.uid), v)
      qc.invalidateQueries({ queryKey: keys.briefs })
    },
    onError: (e) => {
      if (e instanceof ApiError && e.status === 409) qc.invalidateQueries({ queryKey: ['brief'] })
    },
  })
}
