import { describe, expect, it } from 'vitest'
import { WatchRefusal } from '@/lib/api/watch-refusal'
import type { Problem } from '@/lib/errors/problem/problem'

describe('WatchRefusal', () => {
  it('wraps the problem', () => {
    const problem = { message: 'refused' } as Problem
    const error = new WatchRefusal(problem)
    expect(error.problem).toBe(problem)
    expect(error.message).toBe('refused')
    expect(error.name).toBe('WatchRefusal')
  })
})
