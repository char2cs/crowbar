import { describe, expect, it } from 'vitest'
import { dropLineBox } from '@/components/layout/drop-indicator/drop-indicator'

const row = (top: number, left: number) => ({ top, bottom: top + 36, left, width: 240 })

describe('the line', () => {
  it.each([
    ['sits on the top edge of the target row for a "before"', row(100, 0), 'before', { top: 99 }],
    ['sits on its bottom edge for an "after"', row(100, 0), 'after', { top: 135 }],
    ['inherits the depth from the row it marks', row(100, 28), 'before', { left: 36 }],
    [
      'never goes negative on a row narrower than its own insets',
      { top: 0, bottom: 36, left: 0, width: 4 },
      'before',
      { width: 0 },
    ],
  ] as const)('%s', (_name, rect, position, expected) => {
    expect(dropLineBox(rect, position)).toMatchObject(expected)
  })

  it('insets into the row, leaving room for the end-cap', () => {
    expect(dropLineBox(row(100, 0), 'before')).toEqual({ left: 8, top: 99, width: 230 })
  })
})
