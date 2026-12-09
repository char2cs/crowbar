import { describe, expect, it } from 'vitest'
import { visibleBand } from '@/review/components/diff/visible-band'

const PATHS = ['a', 'b', 'c', 'd', 'e']

function viewer(scrollTop: number, height: number, tops: Record<string, number>) {
  return {
    getScrollTop: () => scrollTop,
    getHeight: () => height,
    getTopForItem: (id: string) => tops[id],
  }
}

const TOPS = { a: 0, b: 100, c: 200, d: 300, e: 400 }

describe('visibleBand', () => {
  it.each([
    { scrollTop: 0, height: 150, band: { first: 0, last: 1 } },
    { scrollTop: 150, height: 200, band: { first: 1, last: 3 } },
    { scrollTop: 1000, height: 100, band: { first: 4, last: 4 } },
    { scrollTop: 0, height: 0, band: { first: 0, last: 0 } },
  ])('at scroll $scrollTop with height $height shows $band', ({ scrollTop, height, band }) => {
    expect(visibleBand(viewer(scrollTop, height, TOPS), PATHS)).toEqual(band)
  })

  it('stays on the first item while the layout of the others is not measured', () => {
    expect(visibleBand(viewer(500, 100, {}), PATHS)).toEqual({ first: 0, last: 0 })
  })
})
