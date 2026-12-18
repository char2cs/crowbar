import { describe, expect, it } from 'vitest'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'

describe('HostNotResolvedError', () => {
  it.each([
    {
      name: 'without project',
      build: () => new HostNotResolvedError('chat', 'c1', 'gone'),
      message: 'no host resolved for chat c1: gone',
    },
    {
      name: 'with project',
      build: () => new HostNotResolvedError('workspace', 'w1', 'gone', 'p1'),
      message: 'no host resolved for workspace w1 (project p1): gone',
    },
  ])('formats $name', ({ build, message }) => {
    const error = build()
    expect(error.message).toBe(message)
    expect(error.name).toBe('HostNotResolvedError')
    expect(error.unavailable).toBeNull()
  })
})
