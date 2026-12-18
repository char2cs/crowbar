import { describe, expect, it } from 'vitest'
import { OperationFailedError } from '@/lib/errors/operation-failed-error'
import type { Problem } from '@/lib/errors/problem/problem'

describe('OperationFailedError', () => {
  it('exposes the problem and operation id', () => {
    const problem = { message: 'denied' } as Problem
    const error = new OperationFailedError(problem, 'op-1')
    expect(error.problem).toBe(problem)
    expect(error.operationId).toBe('op-1')
    expect(error.message).toBe('denied')
    expect(error.name).toBe('OperationFailedError')
  })
})
