import { describe, expect, it } from 'vitest'
import { calculateLineHeight } from '@/features/editor/lib/monaco-api/line-height'

describe('calculateLineHeight', () => {
  it.each([
    [14, undefined, 20],
    [13, undefined, 19],
    [10, 1.5, 15],
    [11, 1.5, 17],
  ])('font size %s with multiplier %s gives %s', (fontSize, multiplier, expected) => {
    expect(calculateLineHeight(fontSize, multiplier)).toBe(expected)
  })
})
