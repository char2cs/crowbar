import type { PageOwner } from './page-owner'
import type { ActionCall } from '@/lib/api/extension/action-call'
import { runAction } from '@/lib/api/extension/run-action'
import { ApiError } from '@/lib/errors/problem/api-error'
import { problemOf } from '@/lib/errors/problem/problem'
import type { RpcFailure } from '@/sdk/payload/rpc-failure'

const UNREADABLE = 'the answer could not be read'
const UNAVAILABLE = 'Unavailable'
const REJECTED = 'Rejected'

const CODES: Readonly<Record<string, string>> = Object.freeze({
  needs_approval: 'NeedsApproval',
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

function callOf(owner: PageOwner, action: string, values: unknown): ActionCall {
  const { extensionId, spaceId, folderId, threadId } = owner
  const ids = { extensionId, spaceId, folderId, threadId }
  return { ...ids, action, origin: 'page', values: values ?? undefined }
}

export async function askAsPage(
  owner: PageOwner,
  action: string,
  values: unknown,
): Promise<PageAnswer> {
  try {
    return answerOf(await runAction<Answered>(callOf(owner, action, values)))
  } catch (error) {
    return { error: failureOf(error) }
  }
}
