import type { ProblemCode } from '@/lib/errors/problem'

export interface SendFailure {
  status?: number
  code?: ProblemCode
  message: string
}
