// Human-readable rule: the source of truth is the validated rule from the cell, not the LLM's wording.
import type { Condition } from './api'

const label: Record<string, string> = {
  page_view: 'viewed', cart_add: 'added to cart', purchase: 'purchased',
  skin_care: 'skin care', makeup: 'makeup', hair_care: 'hair care', fragrance: 'fragrance', body_care: 'body care',
}

export function since(referenceAt: string, days: number, tz: string): string {
  const d = new Date(new Date(referenceAt).getTime() - days * 86400_000)
  return d.toLocaleString('en-GB', { timeZone: tz, dateStyle: 'medium', timeStyle: 'short' })
}

export function describe(c: Condition, referenceAt: string, tz: string, currency: string): string {
  const window = c.within_days ? ` in the last ${c.within_days} days (since ${since(referenceAt, c.within_days, tz)})` : ' ever'
  switch (c.kind) {
    case 'attribute':
      return `${c.field} ${c.op === 'not_in' ? 'is not' : 'is'} ${(c.values ?? []).join(', ')}`
    case 'age':
      if (c.min_age != null && c.max_age != null) return `aged ${c.min_age}–${c.max_age}`
      return c.min_age != null ? `aged ${c.min_age} or older` : `aged ${c.max_age} or younger`
    case 'signed_up':
      return `signed up${window}`
    case 'event': {
      const n = c.min_count && c.min_count > 1 ? ` at least ${c.min_count} times` : ''
      const what = `${label[c.event ?? ''] ?? c.event}${c.category ? ' ' + (label[c.category] ?? c.category) : ''}`
      return `${c.negate ? 'has NOT ' : ''}${what}${n}${window}`
    }
    case 'spend':
      return `spent more than ${c.over?.toLocaleString('en-US')} ${currency}${c.category ? ' on ' + (label[c.category] ?? c.category) : ''}${window}`
  }
}
