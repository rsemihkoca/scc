// Types mirror the Go structs of scc-backend/brief-service. Keep them in step.

export type Tenant = { id: string; name: string; sector: string; currency: string }

export type Overview = {
  tenant: Tenant
  contacts: number
  sms_granted: number
  email_granted: number
  events: { page_view: number; cart_add: number; purchase: number }
}

export type BriefStatus = 'draft' | 'clarifying' | 'audience_ready' | 'rejected'

export type Brief = { id: number; text: string; version: number; status: BriefStatus; created_at: string }

export type Version = { version: number; text: string; source: 'user' | 'clarification'; created_at: string }

export type Counts = { total: number; sms: number; email: number; both: number }

export type Segment = { label: string; count: number; kept: boolean }
export type Stage = { label: string; segments: Segment[] }

export type Audience = {
  rule: unknown
  hash: string
  conditions: string[]
  channels: ('sms' | 'email')[]
  counts: Counts
  stages: Stage[]
  warnings: string[]
}

export type Option = { label: string; brief_addition: string; counts: Counts }
export type Question = { topic: string; question: string; options: Option[] }

export type Feedback = {
  mapped: { phrase: string; meaning: string }[]
  assumptions: string[]
  unmapped: { phrase: string; reason: string }[]
  content: string[]
}

// One planning attempt's outcome: a closed union on "status" (no optional fields, no nulls).
export type Outcome =
  | { status: 'ready'; audience: Audience; feedback: Feedback }
  | { status: 'clarify'; questions: Question[]; feedback: Feedback }
  | { status: 'reject'; reason: string; findings: { kind: string; phrase: string }[]; feedback: Feedback }
  | { status: 'error'; error: string }

export type Plan = {
  id: number
  brief_version: number
  reference_at: string
  status: Outcome['status']
  model: string
  prompt_version: string
  result: Outcome
  duration_ms: number
  created_at: string
}

export type BriefView = { brief: Brief; versions: Version[]; plan: Plan }

export type Choice = { kind: 'option'; index: number } | { kind: 'text'; text: string }
export type AnswerInput = { question: number; choice: Choice }

async function call<T>(method: 'GET' | 'POST', url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const data: unknown = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error((data as { error?: string }).error ?? `HTTP ${res.status}`)
  return data as T
}

export const api = {
  overview: () => call<Overview>('GET', '/api/overview'),
  briefs: () => call<Brief[]>('GET', '/api/briefs'),
  brief: (id: number) => call<BriefView>('GET', `/api/briefs/${id}`),
  createBrief: (text: string) => call<BriefView>('POST', '/api/briefs', { text }),
  answer: (id: number, planId: number, answers: AnswerInput[]) =>
    call<BriefView>('POST', `/api/briefs/${id}/answers`, { plan_id: planId, answers }),
  replan: (id: number) => call<BriefView>('POST', `/api/briefs/${id}/replan`),
}

export const fmt = (n: number): string => n.toLocaleString('en-US')

// Something that is loading, loaded or failed: one value, never a null placeholder.
export type Load<T> = { kind: 'loading' } | { kind: 'ready'; value: T } | { kind: 'failed'; error: string }

export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e))
