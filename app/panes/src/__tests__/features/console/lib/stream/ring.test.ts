import { describe, expect, it } from 'vitest'
import { appendCapped } from '@/features/console/lib/stream/ring'

describe('appendCapped', () => {
  it.each([
    ['appends below the cap', [1, 2], [3], 5, [1, 2, 3]],
    ['drops the oldest items past the cap', [1, 2, 3], [4, 5], 4, [2, 3, 4, 5]],
    ['keeps only the newest of a long batch', [], [1, 2, 3, 4], 2, [3, 4]],
  ])('%s', (_case, list, added, cap, expected) => {
    expect(appendCapped(list, added, cap)).toEqual(expected)
  })

  it('does not mutate its inputs', () => {
    const list = [1, 2]
    const result = appendCapped(list, [], 5)
    expect(result).not.toBe(list)
    expect(list).toEqual([1, 2])
  })
})
