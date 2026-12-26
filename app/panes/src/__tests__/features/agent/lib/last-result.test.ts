import { describe, expect, it, vi } from 'vitest'
import { lastResult } from '@/features/agent/lib/last-result'

describe('lastResult', () => {
  it('computes once per key and keeps only the latest', () => {
    const compute = vi.fn((arg: { key: string; value: number }) => arg.value)
    const read = lastResult((arg: { key: string; value: number }) => arg.key, compute)

    expect(read({ key: 'a', value: 1 })).toBe(1)
    expect(read({ key: 'a', value: 2 })).toBe(1)
    expect(read({ key: 'b', value: 3 })).toBe(3)
    expect(read({ key: 'a', value: 4 })).toBe(4)
    expect(compute).toHaveBeenCalledTimes(3)
  })
})
