import { describe, expect, it } from 'vitest'
import { UserFacingError } from '@/lib/errors/user-facing-error'

describe('UserFacingError', () => {
  it('carries the message, name and cause', () => {
    const cause = new Error('root')
    const error = new UserFacingError('shown', { cause })
    expect(error).toBeInstanceOf(Error)
    expect(error.name).toBe('UserFacingError')
    expect(error.message).toBe('shown')
    expect(error.cause).toBe(cause)
  })
})
