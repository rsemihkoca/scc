// Types mirror the Go structs in services/campaign. Keep them in step.

export type Brand = {
  id: string
  name: string
  sector: string
  currency: string
}

export type Overview = {
  brand: Brand
  customers: number
  sms_granted: number
  email_granted: number
  events: {
    page_view: number
    cart_add: number
    purchase: number
  }
}

export async function getOverview(): Promise<Overview> {
  const res = await fetch('/api/overview')
  if (!res.ok) throw new Error(`overview: HTTP ${res.status}`)
  return (await res.json()) as Overview
}
