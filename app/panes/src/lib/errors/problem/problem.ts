import { ApiError } from '@/lib/errors/problem/api-error'
import { OperationFailedError } from '@/lib/errors/operation-failed-error'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'

const INTERNAL: ProblemCode = 'internal'

export interface Problem {
  code: ProblemCode
  message: string
  extension?: string
}

export function problemOf(error: unknown): Problem {
  if (error instanceof ApiError || error instanceof OperationFailedError) return error.problem
  if (error instanceof Error) return { code: INTERNAL, message: error.message }
  return { code: INTERNAL, message: String(error) }
}
