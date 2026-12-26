import { describe, expect, it } from 'vitest'
import { UnreachableError } from '@/lib/errors/unreachable-error'
import { UserFacingError } from '@/lib/errors/user-facing-error'

describe('UnreachableError', () => {
  it('is a user-facing error named UnreachableError', () => {
    const error = new UnreachableError('offline')
    expect(error).toBeInstanceOf(UserFacingError)
    expect(error.name).toBe('UnreachableError')
    expect(error.message).toBe('offline')
  })
})
