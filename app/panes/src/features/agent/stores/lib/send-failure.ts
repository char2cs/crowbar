import type { ProblemCode } from '@/lib/errors/problem-code'

export interface SendFailure {
  status?: number
  code?: ProblemCode
  message: string
}
