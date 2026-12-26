import type { Problem } from '@/lib/errors/problem/problem'

export class OperationFailedError extends Error {
  readonly problem: Problem
  readonly operationId: string
  constructor(problem: Problem, operationId: string) {
    super(problem.message)
    this.name = 'OperationFailedError'
    this.problem = problem
    this.operationId = operationId
  }
}
