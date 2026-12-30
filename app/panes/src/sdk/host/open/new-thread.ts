import { page } from '../../page-api.js'
import { MAX_STATE_BYTES } from '../../sdk-limits.js'
import type { FlowName } from '../flow-name.js'
import { isFilled, refuse } from '../refusal.js'
import type { NewThreadRequest } from './new-thread-request.js'

const NOT_AN_OBJECT = 'newThread takes an object with folderId, flow and text.'
const NOT_A_ROW = 'newThread takes folderId as the id of a row.'
const NOT_A_FLOW = 'newThread takes flow as the id of one of your flows.'
const NOT_A_TEXT = `newThread takes text as text of at most ${MAX_STATE_BYTES} bytes.`

function fitsInPane(text: unknown): boolean {
  if (typeof text !== 'string') return false
  return new TextEncoder().encode(JSON.stringify({ text })).length <= MAX_STATE_BYTES
}

function problemOf(request: NewThreadRequest): string | null {
  if (typeof request !== 'object' || request === null) return NOT_AN_OBJECT
  const { folderId, flow, text } = request
  if (folderId !== undefined && !isFilled(folderId)) return NOT_A_ROW
  if (flow !== undefined && !isFilled(flow)) return NOT_A_FLOW
  if (text !== undefined && !fitsInPane(text)) return NOT_A_TEXT
  return null
}

function ownFlow(typeId: string, id: string): FlowName {
  const [, ext] = typeId.split('.')
  return { ext, id }
}

export function newThread(request: NewThreadRequest = {}): Promise<void> {
  const problem = problemOf(request)
  if (problem) return refuse(problem)
  const { folderId, flow, text } = request
  const client = page()
  const named = flow === undefined ? undefined : ownFlow(client.typeId, flow)
  return client.ask({ kind: 'shell.newThread', folderId, flow: named, text })
}
