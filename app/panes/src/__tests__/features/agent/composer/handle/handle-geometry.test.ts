import { describe, expect, it } from 'vitest'

import {
  COMPOSER_LINE_HEIGHT,
  handleOffset,
  isMultiline,
} from '@/features/agent/composer/handle/handle-geometry'

describe('handleOffset', () => {
  it('sits inline on one line', () => {
    expect(handleOffset(COMPOSER_LINE_HEIGHT)).toBe(0)
  })

  it.each([
    [40, 20],
    [60, 40],
    [80, 60],
  ])('rides the LAST line as the box grows: %d -> %d', (height, offset) => {
    expect(handleOffset(height)).toBe(offset)
  })

  it.each([0, 12])('never goes negative on a sub-line measurement of %d', (height) => {
    expect(handleOffset(height)).toBe(0)
  })
})

describe('isMultiline', () => {
  it.each([20, 24.5])('tolerates fractional height %d on a single line', (height) => {
    expect(isMultiline(height)).toBe(false)
  })

  it.each([40, 60])(
    'turns into the rounded rectangle at %d once a second line appears',
    (height) => {
      expect(isMultiline(height)).toBe(true)
    },
  )
})
