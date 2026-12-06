// The brief service's API. Every type comes from its OpenAPI document (src/api-types.ts, generated
// by `make api-types`); nothing here is written by hand except the names.
import createClient from 'openapi-fetch'
import type { components, paths } from '@/api-types'

type S = components['schemas']

export type Overview = S['Overview']
export type Brief = S['Brief']
export type Entry = S['Entry']
export type Folder = S['Folder']
export type BriefView = S['View']
export type Version = S['Version']
export type Outcome = S['View']['plan']['outcome']
export type Audience = S['Audience']
export type Funnel = S['Funnel']
export type Question = S['QuestionView']
export type Feedback = S['Feedback']
export type AnswerInput = S['AnswerRequest']['answers'][number]
export type CampaignDetails = S['Details']
export type Message = S['Message']
export type Alternatives = S['Alternatives']
export type Review = S['Review']
export type Problem = S['Problem']
export type Spec = S['Spec']
export type Progress = S['Progress']
export type ChannelCounts = S['ChannelCounts']
export type DeliveryRow = S['Row']
export type Attempt = S['Attempt']
export type DeliveryFilter = { status: DeliveryRow['status'] | ''; channel: DeliveryRow['channel'] | ''; person: string }

const client = createClient<paths>({ baseUrl: '' })

// ApiError is a failed call: its HTTP status (decisions use it, e.g. 409 = someone acted first) and
// the problem's detail (RFC 9457) as the message people read.
export class ApiError extends Error {
  readonly status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function unwrap<T>(p: Promise<{ data?: T; error?: { detail?: string; title?: string }; response: Response }>): Promise<T> {
  const { data, error, response } = await p
  if (error !== undefined || data === undefined) {
    throw new ApiError(response.status, error?.detail || error?.title || `HTTP ${response.status}`)
  }
  return data
}

// done: an answer with no body (204); only an error is read.
async function done(p: Promise<{ error?: { detail?: string; title?: string }; response: Response }>): Promise<void> {
  const { error, response } = await p
  if (error !== undefined || !response.ok) {
    throw new ApiError(response.status, error?.detail || error?.title || `HTTP ${response.status}`)
  }
}

export const api = {
  overview: () => unwrap(client.GET('/api/overview')),
  briefs: () => unwrap(client.GET('/api/briefs')),
  brief: (id: number) => unwrap(client.GET('/api/briefs/{id}', { params: { path: { id } } })),
  briefByUid: (uid: string) => unwrap(client.GET('/api/b/{uid}', { params: { path: { uid } } })),
  createBrief: (text: string) => unwrap(client.POST('/api/briefs', { body: { text } })),
  deleteBrief: (id: number) => done(client.DELETE('/api/briefs/{id}', { params: { path: { id } } })),
  moveBrief: (id: number, folderId: number) =>
    done(client.PUT('/api/briefs/{id}/folder', { params: { path: { id } }, body: { folder_id: folderId } })),
  folders: () => unwrap(client.GET('/api/folders')),
  createFolder: (name: string) => unwrap(client.POST('/api/folders', { body: { name } })),
  renameFolder: (id: number, name: string) => unwrap(client.PATCH('/api/folders/{id}', { params: { path: { id } }, body: { name } })),
  deleteFolder: (id: number) => done(client.DELETE('/api/folders/{id}', { params: { path: { id } } })),
  answer: (id: number, planId: number, answers: AnswerInput[]) =>
    unwrap(client.POST('/api/briefs/{id}/answers', { params: { path: { id } }, body: { plan_id: planId, answers } })),
  replan: (id: number) => unwrap(client.POST('/api/briefs/{id}/replan', { params: { path: { id } } })),
  createCampaign: (briefId: number) => unwrap(client.POST('/api/briefs/{id}/campaign', { params: { path: { id: briefId } } })),
  briefCampaign: (briefId: number) => unwrap(client.GET('/api/briefs/{id}/campaign', { params: { path: { id: briefId } } })),
  options: (id: number, request: string) =>
    unwrap(client.POST('/api/campaigns/{id}/options', { params: { path: { id } }, body: { request } })),
  start: (id: number) => unwrap(client.POST('/api/campaigns/{id}/start', { params: { path: { id } } })),
  schedule: (id: number, startAt: string) =>
    unwrap(client.PUT('/api/campaigns/{id}/schedule', { params: { path: { id } }, body: { start_at: startAt } })),
  unschedule: (id: number) => unwrap(client.DELETE('/api/campaigns/{id}/schedule', { params: { path: { id } } })),
  editMessages: (id: number, expected: number, message: Message) =>
    unwrap(client.POST('/api/campaigns/{id}/messages', { params: { path: { id } }, body: { expected_version: expected, message } })),
  review: (id: number) => unwrap(client.GET('/api/campaigns/{id}/review', { params: { path: { id } } })),
  approve: (id: number, version: number, acknowledged: string[]) =>
    unwrap(client.POST('/api/campaigns/{id}/approve', { params: { path: { id } }, body: { message_version: version, acknowledged } })),
  progress: (id: number) => unwrap(client.GET('/api/campaigns/{id}/progress', { params: { path: { id } } })),
  deliveries: (id: number, f: DeliveryFilter, before: number) =>
    unwrap(client.GET('/api/campaigns/{id}/deliveries', { params: { path: { id }, query: { ...f, before, limit: 50 } } })),
  attempts: (id: number) => unwrap(client.GET('/api/deliveries/{id}/attempts', { params: { path: { id } } })),
  pause: (id: number) => unwrap(client.POST('/api/campaigns/{id}/pause', { params: { path: { id } } })),
  resume: (id: number) => unwrap(client.POST('/api/campaigns/{id}/resume', { params: { path: { id } } })),
  stop: (id: number) => unwrap(client.POST('/api/campaigns/{id}/stop', { params: { path: { id } } })),
  undo: (id: number, planId: number) =>
    unwrap(client.POST('/api/briefs/{id}/undo', { params: { path: { id } }, body: { plan_id: planId } })),
}

export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e))

export const fmt = (n: number): string => n.toLocaleString('en-US')
