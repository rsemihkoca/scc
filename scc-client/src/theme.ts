// Theme: what each state looks like, in one place (SSOT). Components never pick a color for a
// status themselves; they ask here. Colors are Nuxt UI's semantic names, so light/dark and the
// palette (vite.config.ts: primary violet, neutral zinc) change in one place.
//
// s()/vs(): fluid sizes for inline styles (charts, bars), the CSS twin of theme.css: s(n) grows
// with the viewport's width, vs(n) with its height, between a phone and a wide screen.
import type { BriefView, CampaignDetails, DeliveryRow } from '@/api'

export type Tone = 'primary' | 'success' | 'warning' | 'error' | 'neutral'

/** Text, background and badge classes per tone (static strings so Tailwind sees them). */
export const toneText: Record<Tone, string> = {
  primary: 'text-primary', success: 'text-success', warning: 'text-warning', error: 'text-error', neutral: 'text-muted',
}
export const toneBg: Record<Tone, string> = {
  primary: 'bg-primary', success: 'bg-success', warning: 'bg-warning', error: 'bg-error', neutral: 'bg-accented',
}

export const briefTone: Record<BriefView['brief']['status'], Tone> = {
  draft: 'neutral', clarifying: 'warning', audience_ready: 'success', rejected: 'error',
}

export const campaignTone: Record<CampaignDetails['campaign']['status'], Tone> = {
  draft: 'neutral', approved: 'neutral', sending: 'primary', paused: 'warning', completed: 'success', stopped: 'error',
}

export const deliveryTone: Record<DeliveryRow['status'], Tone> = {
  pending: 'neutral', sent: 'success', failed: 'error', skipped_no_consent: 'warning',
  skipped_invalid_address: 'warning', cancelled: 'neutral',
}

export const deliveryLabel: Record<DeliveryRow['status'], string> = {
  pending: 'pending', sent: 'sent', failed: 'failed', skipped_no_consent: 'no consent',
  skipped_invalid_address: 'bad address', cancelled: 'cancelled',
}

// Fluid sizes: n px on a 360px-wide (s) or 640px-tall (vs) screen, scaled by the viewport and
// capped at 1.4× (so a 4K monitor does not blow it up).
const fluid = (n: number, base: number, unit: 'vw' | 'vh') =>
  `clamp(${n}px, ${((n / base) * 100).toFixed(3)}${unit}, ${n * 1.4}px)`
export const s = (n: number): string => fluid(n, 360, 'vw')
export const vs = (n: number): string => fluid(n, 640, 'vh')
