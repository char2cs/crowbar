import { describe, expect, it } from 'vitest'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'

describe('HostNotResolvedError', () => {
  it.each([
    {
      name: 'without project',
      args: ['chat', 'c1', 'gone'] as const,
      message: 'no host resolved for chat c1: gone',
    },
    {
      name: 'with project',
      args: ['workspace', 'w1', 'gone', 'p1'] as const,
      message: 'no host resolved for workspace w1 (project p1): gone',
    },
  ])('formats $name', ({ args, message }) => {
    const error = new HostNotResolvedError(...args)
    expect(error.message).toBe(message)
    expect(error.name).toBe('HostNotResolvedError')
    expect(error.unavailable).toBeNull()
  })
})
