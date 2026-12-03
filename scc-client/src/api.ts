// Types mirror the Go structs of services/brief. Keep them in step.

export type Brand = { id: string; name: string; sector: string; currency: string }

export type Overview = {
  brand: Brand
  customers: number
  sms_granted: number
  email_granted: number
  events: { page_view: number; cart_add: number; purchase: number }
}

export type BriefStatus = 'draft'

export type Brief = {
  id: number
  text: string
  status: BriefStatus
  created_at: string
}

async function call<T>(method: 'GET' | 'POST', url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const data: unknown = await res.json().catch(() => ({}))
  if (!res.ok) {
    const msg = (data as { error?: string }).error ?? `HTTP ${res.status}`
    throw new Error(msg)
  }
  return data as T
}

export const api = {
  overview: () => call<Overview>('GET', '/api/overview'),
  briefs: () => call<Brief[]>('GET', '/api/briefs'),
  createBrief: (text: string) => call<Brief>('POST', '/api/briefs', { text }),
}
