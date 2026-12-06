import { afterEach, expect, it, vi } from 'vitest'
import { ApiError, type CampaignDetails } from '@/api'
import { generate, type GenerationEvents } from '@/generate'

const saved: CampaignDetails = {
  campaign: {
    id: 7, brief_id: 1, plan_id: 2, message_version: 1, status: 'draft',
    created_at: '2026-12-01T00:00:00Z', rule: {}, rule_hash: 'hash',
  },
  problems: [],
  specs: [],
  versions: [{
    version: 1, source: 'ai', model: 'test', created_at: '2026-12-01T00:00:00Z',
    message: { sms: 'Merhaba', email_subject: 'Kampanya', email_body: 'Duyuru' },
  }],
}

const encoder = new TextEncoder()
const frame = (event: string, data: unknown) => `event: ${event}\ndata: ${JSON.stringify(data)}\n\n`
const text = (delta: string) => frame('text', { delta })
const done = frame('done', saved)

function generateFrom(...chunks: (string | Uint8Array)[]) {
  const draft = vi.fn<GenerationEvents['draft']>()
  const retry = vi.fn<GenerationEvents['retry']>()
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      for (const chunk of chunks) controller.enqueue(typeof chunk === 'string' ? encoder.encode(chunk) : chunk)
      controller.close()
    },
  })
  vi.stubGlobal('fetch', async () => new Response(body, { headers: { 'Content-Type': 'text/event-stream' } }))
  return { draft, retry, result: generate(7, { draft, retry }) }
}

afterEach(() => vi.unstubAllGlobals())

it('reassembles an event split through its name, data and blank-line delimiter', async () => {
  const event = text('{"sms":"Merhaba"}')
  const { draft, result } = generateFrom(event.slice(0, 9), event.slice(9, 24), event.slice(24, -1), '\n' + done)
  await result
  expect(draft.mock.calls).toEqual([[{ sms: 'Merhaba' }]])
})

it('preserves a Turkish character whose UTF-8 bytes arrive in different chunks', async () => {
  const event = text('{"sms":"İstanbul"}')
  const bytes = encoder.encode(event)
  const split = encoder.encode(event.slice(0, event.indexOf('İ'))).length + 1
  const { draft, result } = generateFrom(bytes.subarray(0, split), bytes.subarray(split), done)
  await result
  expect(draft.mock.calls).toEqual([[{ sms: 'İstanbul' }]])
})

it('accumulates text deltas and previews incomplete JSON as it arrives', async () => {
  const { draft, result } = generateFrom(text('{"sms":"Mer'), text('haba","email_subject":"Kampanya"}'), done)
  await result
  expect(draft.mock.calls).toEqual([
    [{ sms: 'Mer' }],
    [{ sms: 'Merhaba', email_subject: 'Kampanya' }],
  ])
})

it('reports retry problems and starts the next draft from empty text', async () => {
  const problems = ['SMS too long']
  const { draft, retry, result } = generateFrom(
    text('{"sms":"Old message","email_subject":"Old subject"}'),
    frame('retry', { problems }),
    text('{"sms":"New message"}'),
    done,
  )
  await result
  expect(retry.mock.calls).toEqual([[problems]])
  expect(draft.mock.calls).toEqual([
    [{ sms: 'Old message', email_subject: 'Old subject' }],
    [{ sms: 'New message' }],
  ])
})

it('resolves with the stored details from done rather than the streamed draft', async () => {
  const { result } = generateFrom(text('{"sms":"Working draft"}'), done)
  await expect(result).resolves.toEqual(saved)
})

it('rejects with the detail from a failed terminal event', async () => {
  const { result } = generateFrom(text('{"sms":"Unfinished"}'), frame('failed', { detail: 'Generation failed' }))
  await expect(result).rejects.toBeInstanceOf(ApiError)
  await expect(result).rejects.toMatchObject({ status: 500, message: 'Generation failed' })
})

it('rejects an EOF after text but without a terminal event', async () => {
  const { result } = generateFrom(text('{"sms":"Unfinished"}'))
  await expect(result).rejects.toMatchObject({ status: 502, message: 'The stream ended without a result.' })
})
