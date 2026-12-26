import { describe, expect, it } from 'vitest'
import { percentsToPx, pxToPercents } from '@/features/panes/lib/layout/split-sizing'

describe('pxToPercents', () => {
  it.each([
    ['produces a 50/50 split for a centered divider', 1000, 500, [50, 50]],
    ['keeps an in-range drag where it was dropped', 1000, 250, [25, 75]],
    ['clamps the first pane to the minimum when dragged too small', 1000, 0, [10, 90]],
    ['clamps the second pane to the minimum when first dragged too large', 1000, 1000, [90, 10]],
    ['centres the divider when the container is smaller than 2x min', 100, 10, [50, 50]],
  ])('%s', (_, container, position, expected) => {
    expect(pxToPercents(container, position, 100)).toEqual(expected)
  })

  it.each([
    ['an arbitrary drag', 1000, 333],
    ['a drag clamped to the minimum', 1000, 0],
    ['a degenerate (zero) container', 0, 0],
    ['a container smaller than 2x min', 100, 50],
  ])('sums to exactly 100 and stays finite and non-negative for %s', (_, container, position) => {
    const [a, b] = pxToPercents(container, position, 100)
    expect(a + b).toBe(100)
    expect(Number.isFinite(a) && Number.isFinite(b)).toBe(true)
    expect(Math.min(a, b)).toBeGreaterThanOrEqual(0)
  })
})

describe('percentsToPx', () => {
  it.each([
    ['converts a 50/50 split to half the container each', [50, 50], [500, 500]],
    ['handles a 70/30 split', [70, 30], [700, 300]],
  ] as const)('%s', (_, percents, expected) => {
    expect(percentsToPx(1000, [...percents])).toEqual(expected)
  })

  it('sums to the container size (no lost pixels from rounding)', () => {
    const [a, b] = percentsToPx(1000, [33.3333, 66.6667])
    expect(a + b).toBe(1000)
  })
})
