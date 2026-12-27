import { describe, expect, it } from 'vitest'
import { visibleRange } from '@/rows/visible-range'

describe('visibleRange', () => {
  it.each([
    { name: 'the start of a long list', top: 100, last: 45, first: 0 },
    { name: 'the middle of a long list', top: -10_000, first: 480, last: 550 },
    { name: 'the end of a long list', top: -1_999_400, first: 99_950, last: 100_000 },
    { name: 'a list above the frame', top: -3_000_000, first: 100_000, last: 100_000 },
    { name: 'a list below the frame', top: 5_000, first: 0, last: 0 },
  ])('covers $name with some rows around it', ({ top, first, last }) => {
    expect(visibleRange(top, { top: 0, bottom: 600 }, 20, 100_000)).toEqual({ first, last })
  })
})
