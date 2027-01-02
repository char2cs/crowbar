import type { Problem } from '@/lib/errors/problem/problem'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'

const HTTP_NOT_FOUND = 404

const CATEGORY_BY_STATUS: Record<number, ProblemCode> = {
  400: 'invalid_argument',
  401: 'unauthorized',
  403: 'forbidden',
  [HTTP_NOT_FOUND]: 'not_found',
  409: 'conflict',
  413: 'too_large',
  422: 'unprocessable',
  424: 'failed_dependency',
  502: 'bad_gateway',
  503: 'unavailable',
  504: 'timeout',
}

function categoryFor(status: number): ProblemCode {
  return CATEGORY_BY_STATUS[status] ?? 'internal'
}

export class ApiError extends Error {
  readonly status: number
  readonly problem: Problem
  readonly isCoded: boolean
  readonly data?: unknown
  readonly hostId?: string
  constructor(
    message: string,
    status: number,
    code?: string,
    context?: { data?: unknown; hostId?: string },
  ) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.problem = { code: (code as ProblemCode | undefined) ?? categoryFor(status), message }
    this.isCoded = code !== undefined
    this.data = context?.data
    this.hostId = context?.hostId
  }
}

export function isMissingRouteError(err: unknown): boolean {
  return err instanceof ApiError && err.status === HTTP_NOT_FOUND && !err.isCoded
}

export function isNotFoundError(err: unknown): boolean {
  return err instanceof ApiError && err.status === HTTP_NOT_FOUND
}
