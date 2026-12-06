// The message generation stream (POST, server-sent events). The model writes JSON; each "text"
// event is the next piece of it, read leniently as it grows so the previews fill in live. "retry"
// restarts the text (the draft went back to the model); "done" is the stored result.
import { createParser } from 'eventsource-parser'
import { ALL, parse } from 'partial-json'
import { ApiError, type CampaignDetails, type Message } from '@/api'

export type GenerationEvents = {
  draft: (partial: Partial<Message>) => void
  retry: (problems: string[]) => void
}

export async function generate(campaignId: number, on: GenerationEvents): Promise<CampaignDetails> {
  const res = await fetch(`/api/campaigns/${campaignId}/generate`, { method: 'POST', headers: { Accept: 'text/event-stream' } })
  if (!res.ok || !res.body) {
    const problem = (await res.json().catch(() => ({}))) as { detail?: string }
    throw new ApiError(res.status, problem.detail ?? `HTTP ${res.status}`)
  }
  let text = ''
  let result: CampaignDetails | ApiError = new ApiError(502, 'The stream ended without a result.')
  const parser = createParser({
    onEvent(e) {
      const data = JSON.parse(e.data) as Record<string, unknown>
      switch (e.event) {
        case 'text':
          text += String(data['delta'])
          on.draft(readPartial(text))
          break
        case 'retry':
          text = ''
          on.retry(data['problems'] as string[])
          break
        case 'done':
          result = data as unknown as CampaignDetails
          break
        case 'failed':
          result = new ApiError(500, String(data['detail']))
          break
      }
    },
  })
  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader()
  for (;;) {
    const { done, value } = await reader.read()
    if (done) break
    parser.feed(value)
  }
  if (result instanceof ApiError) throw result
  return result
}

function readPartial(text: string): Partial<Message> {
  try {
    return parse(text, ALL) as Partial<Message>
  } catch {
    return {}
  }
}
