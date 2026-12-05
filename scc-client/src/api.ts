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

export type Counts = { total: number; sms: number; email: number }

export type Step = { label: string; count: number }

export type Audience = {
  rule: unknown
  hash: string
  conditions: string[]
  channels: ('sms' | 'email')[]
  counts: Counts
  funnel: Step[]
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

export type Result = {
  status: 'ready' | 'clarify' | 'reject' | 'error'
  audience?: Audience
  questions?: Question[]
  reject_reason?: string
  findings?: { kind: string; phrase: string }[]
  feedback: Feedback
  error?: string
}

export type Plan = {
  id: number
  brief_version: number
  round: number
  reference_at: string
  status: Result['status']
  model: string
  prompt_version: string
  result: Result
  duration_ms: number
}

export type BriefView = { brief: Brief; versions: Version[]; plan: Plan | null }

export type AnswerInput = { question: number; option?: number; text?: string }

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
  answer: (id: number, answers: AnswerInput[]) => call<BriefView>('POST', `/api/briefs/${id}/answers`, { answers }),
  replan: (id: number) => call<BriefView>('POST', `/api/briefs/${id}/replan`),
}

export const fmt = (n: number): string => n.toLocaleString('en-US')
