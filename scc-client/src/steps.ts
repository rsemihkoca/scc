// The whole flow of one brief, with each step's state in a word: the brief's plan, then its
// campaign. Shared by every page of the flow (one source), and which page each step lives on.
import { computed, type Ref } from 'vue'
import { fmt, type BriefView } from '@/api'
import { useCampaign } from '@/queries'
import type { Step } from '@/components/Steps.vue'

// The flow's pages, in order (a page further on slides in from the right) and the page of each step.
export const pages = ['brief', 'message', 'approve', 'sending'] as const
export type Page = (typeof pages)[number]
export const pageOf: Record<string, Page> = {
  brief: 'brief', clarify: 'brief', audience: 'brief', message: 'message', approve: 'approve', send: 'sending',
}

export function useFlowSteps(view: Ref<BriefView>) {
  const campaign = useCampaign(computed(() => view.value.brief.id))
  const current = computed(() => (campaign.data.value?.kind === 'some' ? campaign.data.value.value.campaign : undefined))
  const answered = computed(() => view.value.versions.filter((v) => v.source === 'clarification').length)

  const steps = computed<Step[]>(() => {
    const r = view.value.plan.outcome
    const c = current.value
    return [
      { id: 'brief', title: 'Brief', icon: 'i-lucide-pencil-line', note: `v${view.value.brief.version}` },
      { id: 'clarify', title: 'Clarify', icon: 'i-lucide-circle-help',
        note: r.status === 'clarify' ? `${r.questions.length} to answer` : answered.value ? `${answered.value} answered` : 'not needed' },
      { id: 'audience', title: 'Audience', icon: 'i-lucide-users',
        note: r.status === 'ready' ? fmt(r.audience.counts.total) : r.status === 'planning' ? 'planning…' : '—' },
      { id: 'message', title: 'Message', icon: 'i-lucide-message-square-text', note: c && c.message_version > 0 ? `v${c.message_version}` : '—' },
      { id: 'approve', title: 'Approve', icon: 'i-lucide-badge-check', note: c && c.status !== 'draft' ? 'done' : '—' },
      { id: 'send', title: 'Send', icon: 'i-lucide-send', note: c && c.status !== 'draft' && c.status !== 'approved' ? c.status : '—' },
    ]
  })
  const step = computed<number>(() => {
    const r = view.value.plan.outcome
    const c = current.value
    if (r.status === 'clarify') return 1
    if (r.status !== 'ready') return view.value.brief.version > 1 ? 1 : 0
    if (!c || c.message_version === 0) return 3
    return c.status === 'draft' ? 4 : 5
  })
  return { steps, step, campaign: current }
}
