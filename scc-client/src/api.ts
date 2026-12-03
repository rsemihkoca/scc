// Thin client for the gateway. The gateway decides the brand from the session; nothing here sends a brand.
import { ref } from 'vue'

export type Me = { id: string; name: string; brand: string; time_zone: string }
export type Campaign = { id: number; brief: string; created_by: string; created_at: string }
export type Condition = {
  kind: 'attribute' | 'age' | 'signed_up' | 'event' | 'spend'
  field?: string
  op?: 'in' | 'not_in'
  values?: string[]
  min_age?: number | null
  max_age?: number | null
  within_days?: number | null
  event?: 'page_view' | 'cart_add' | 'purchase'
  category?: string | null
  min_count?: number | null
  negate?: boolean
  over?: number | null
}
export type Rule = { conditions: Condition[]; channels: ('sms' | 'email')[] | null }
export type Feedback = {
  mapped: { phrase: string; meaning: string }[]
  unmapped: { phrase: string; reason: string }[]
  assumptions: string[]
  content: string[]
}
export type Segment = {
  id: number
  reference_at: string
  time_zone: string
  model: string
  prompt_version: string
  rule: Rule | null
  feedback: Feedback | null
  counts: { total: number; sms: number; email: number } | null
  error?: string
  duration_ms: number
}
export type CampaignView = Campaign & { segment: Segment | null }
export type Overview = {
  brand: { id: string; name: string; sector: string; currency: string }
  customers: number
  sms_granted: number
  email_granted: number
  events: Record<string, number>
  seed_anchor_at: string
}

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function call<T>(method: string, url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    credentials: 'same-origin',
  })
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(res.status, (data as { error?: string }).error ?? `HTTP ${res.status}`)
  return data as T
}

export const api = {
  login: (username: string, password: string) => call<Me>('POST', '/api/login', { username, password }),
  logout: () => call<void>('POST', '/api/logout'),
  me: () => call<Me>('GET', '/api/me'),
  overview: () => call<Overview>('GET', '/api/overview'),
  campaigns: () => call<Campaign[]>('GET', '/api/campaigns'),
  campaign: (id: number) => call<CampaignView>('GET', `/api/campaigns/${id}`),
  createCampaign: (brief: string) => call<CampaignView>('POST', '/api/campaigns', { brief }),
  resegment: (id: number) => call<CampaignView>('POST', `/api/campaigns/${id}/segment`),
}

// Session state shared by the layout and pages.
export const me = ref<Me | null>(null)
export const campaigns = ref<Campaign[]>([])

export async function refreshCampaigns() {
  campaigns.value = await api.campaigns()
}
