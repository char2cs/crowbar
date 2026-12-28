import type { PageOwner } from './page-owner'
import type { ActionCall } from '@/lib/api/extension/action-call'
import { runAction } from '@/lib/api/extension/run-action'
import { ApiError } from '@/lib/errors/problem/api-error'
import { problemOf } from '@/lib/errors/problem/problem'
import type { RpcFailure } from '@/sdk/payload/rpc/rpc-failure'

const UNREADABLE = 'the answer could not be read'
const UNAVAILABLE = 'Unavailable'
const REJECTED = 'Rejected'

const CODES: Readonly<Record<string, string>> = Object.freeze({
  needs_approval: 'NeedsApproval',
  host_unreachable: UNAVAILABLE,
  host_identity_changed: UNAVAILABLE,
  daemon_unavailable: UNAVAILABLE,
  forbidden: 'PermissionDenied',
  invalid_argument: 'InvalidParams',
  unavailable: UNAVAILABLE,
})

type PageAnswer = { result: unknown; then?: unknown } | { error: RpcFailure }

interface Answered {
  value?: unknown
  then?: unknown
}

function failureOf(error: unknown): RpcFailure {
  const { code, message } = problemOf(error)
  if (!(error instanceof ApiError)) return { code: UNAVAILABLE, message }
  return { code: Object.hasOwn(CODES, code) ? CODES[code] : REJECTED, message }
}

function valueOf(value: unknown): unknown {
  if (value === undefined || value === '') return null
  if (typeof value !== 'string') throw new SyntaxError(UNREADABLE)
  return JSON.parse(value)
}

function answerOf({ value, then }: Answered): PageAnswer {
  try {
    return { result: valueOf(value), then }
  } catch {
    return { error: { code: REJECTED, message: UNREADABLE } }
  }
}

type Asked = Pick<ActionCall, 'action' | 'origin' | 'values'>

function callOf(owner: PageOwner, { action, origin, values }: Asked): ActionCall {
  const { extensionId, spaceId, folderId, threadId } = owner
  const ids = { extensionId, spaceId, folderId, threadId }
  return { ...ids, action, origin, values: values ?? undefined }
}

export async function postAction(owner: PageOwner, asked: Asked): Promise<PageAnswer> {
  try {
    return answerOf(await runAction<Answered>(callOf(owner, asked)))
  } catch (error) {
    return { error: failureOf(error) }
  }
}
