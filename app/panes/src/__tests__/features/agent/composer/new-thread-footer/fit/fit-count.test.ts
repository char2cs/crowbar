import { describe, expect, it } from 'vitest'
import { fitCount } from '@/features/agent/composer/new-thread-footer/fit/fit-count'

describe('fitCount', () => {
  it.each([
    ['nothing to place', [], 100, 40, 0],
    ['everything fits without the overflow chip', [30, 30, 30], 90, 40, 3],
    ['what does not fit leaves room for the overflow chip', [30, 30, 30], 89, 40, 1],
    ['nothing fits beside the overflow chip', [60, 60], 80, 40, 0],
    ['a narrow row still places what fits whole', [20, 20, 20], 50, 10, 2],
  ])('%s', (_name, widths, available, reserve, expected) => {
    expect(fitCount(widths, available, reserve)).toBe(expected)
  })
})
