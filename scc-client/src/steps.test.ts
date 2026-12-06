import { expect, it } from 'vitest'
import type { CampaignDetails, Outcome } from '@/api'
import { flowStep, pageOf } from '@/steps'

it('puts clarification on the edit page and each later step on its own page', () => {
  expect(pageOf).toEqual({
    brief: 'edit', clarify: 'edit', audience: 'brief', message: 'message', approve: 'approve', send: 'sending',
  })
})

it.each([
  ['planning', 1, 0],
  ['planning', 2, 1],
  ['reject', 1, 0],
  ['error', 1, 0],
  ['clarify', 1, 1],
  ['ready', 1, 2],
] satisfies [Outcome['status'], number, number][])(
  'places a %s brief at version %i on step %i before it has a campaign',
  (status, version, expected) => {
    expect(flowStep(status, version)).toBe(expected)
  },
)

it('stays on Audience when a draft campaign has no message yet', () => {
  expect(flowStep('ready', 1, { status: 'draft', message_version: 0 })).toBe(2)
})

it.each([
  ['draft', 3],
  ['approved', 4],
  ['sending', 5],
  ['paused', 5],
  ['completed', 5],
  ['stopped', 5],
] satisfies [CampaignDetails['campaign']['status'], number][])(
  'places a %s campaign with a saved message on step %i',
  (status, expected) => {
    expect(flowStep('ready', 1, { status, message_version: 1 })).toBe(expected)
  },
)
