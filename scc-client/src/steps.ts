// The whole flow of one brief, with each step's state in a word: the brief's plan, then its
// campaign. Shared by every page of the flow (one source), and which page each step lives on.
import { computed, type Ref } from 'vue'
import { fmt, type BriefView, type CampaignDetails, type Outcome } from '@/api'
import { useCampaign } from '@/queries'

// skipped: a step the brief did not need (no clarification): shown done but not opened.
export type Step = { id: string; title: string; icon: string; note: string; skipped?: boolean }

// The flow's pages, in order (a page further on slides in from the right) and the page of each step.
export const pages = ['edit', 'brief', 'message', 'approve', 'sending'] as const
export type Page = (typeof pages)[number]
export const pageOf: Record<string, Page> = {
  brief: 'edit', clarify: 'edit', audience: 'brief', message: 'message', approve: 'approve', send: 'sending',
}

// The steps before any brief exists (the new-brief screen, or while one loads).
const blank: Step[] = [
  { id: 'brief', title: 'Brief', icon: 'i-lucide-pencil-line', note: 'write' },
  { id: 'clarify', title: 'Clarify', icon: 'i-lucide-circle-help', note: '—' },
  { id: 'audience', title: 'Audience', icon: 'i-lucide-users', note: '—' },
  { id: 'message', title: 'Message', icon: 'i-lucide-message-square-text', note: '—' },
  { id: 'approve', title: 'Approve', icon: 'i-lucide-badge-check', note: '—' },
  { id: 'send', title: 'Send', icon: 'i-lucide-send', note: '—' },
]

// The furthest step whose work exists, not the one that's merely next.
export function flowStep(
  status: Outcome['status'], version: number,
  campaign?: Pick<CampaignDetails['campaign'], 'status' | 'message_version'>,
): number {
  if (status === 'clarify') return 1
  if (status !== 'ready') return version > 1 ? 1 : 0
  if (!campaign || campaign.message_version === 0) return 2
  return campaign.status === 'draft' ? 3 : campaign.status === 'approved' ? 4 : 5 // approved: frozen, not started
}

export function useFlowSteps(maybe: Ref<BriefView | undefined>) {
  const campaign = useCampaign(computed(() => maybe.value?.brief.id ?? 0))
  const current = computed(() => (campaign.data.value?.kind === 'some' ? campaign.data.value.value.campaign : undefined))
  const answered = computed(() => (maybe.value?.versions ?? []).filter((v) => v.source === 'clarification').length)

  const steps = computed<Step[]>(() => {
    const v = maybe.value
    if (!v) return blank
    const r = v.plan.outcome
    const c = current.value
    return [
      { id: 'brief', title: 'Brief', icon: 'i-lucide-pencil-line', note: `v${v.brief.version}` },
      { id: 'clarify', title: 'Clarify', icon: 'i-lucide-circle-help',
        note: r.status === 'clarify' ? `${r.questions.length} to answer` : answered.value ? `${answered.value} answered` : 'not needed',
        skipped: r.status !== 'clarify' && answered.value === 0 && r.status !== 'planning' },
      { id: 'audience', title: 'Audience', icon: 'i-lucide-users',
        note: r.status === 'ready' ? fmt(r.audience.counts.total) : r.status === 'planning' ? 'planning…' : '—' },
      { id: 'message', title: 'Message', icon: 'i-lucide-message-square-text', note: c && c.message_version > 0 ? `v${c.message_version}` : '—' },
      { id: 'approve', title: 'Approve', icon: 'i-lucide-badge-check', note: c && c.status !== 'draft' ? 'done' : '—' },
      { id: 'send', title: 'Send', icon: 'i-lucide-send', note: c && c.status !== 'draft' && c.status !== 'approved' ? c.status : '—' },
    ]
  })
  const step = computed<number>(() => {
    const v = maybe.value
    return v ? flowStep(v.plan.outcome.status, v.brief.version, current.value) : 0
  })
  return { steps, step, campaign: current }
}
