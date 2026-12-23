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

export interface PageCaller {
  extensionId: string
  spaceId: string
  folderId?: string
  threadId?: string
}

export type PageAnswer = { result: unknown; then?: unknown } | { error: RpcFailure }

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

export async function askAsPage(
  caller: PageCaller,
  action: string,
  values: unknown,
): Promise<PageAnswer> {
  const { extensionId, spaceId, folderId, threadId } = caller
  try {
    const answered = await runAction<Answered>({
      extensionId,
      action,
      origin: 'page',
      spaceId,
      folderId,
      threadId,
      values: values ?? undefined,
    })
    return answerOf(answered)
  } catch (error) {
    return { error: failureOf(error) }
  }
}
