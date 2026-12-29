import { afterEach, describe, expect, it, vi } from 'vitest'
import { scrollbarLane, watchScrollbarWidth } from '@/features/agent/chat/view/scrollbar-width'

const reports: (() => void)[] = []
const disconnect = vi.fn()

function sizeProbes(gutter: () => number) {
  reports.length = 0
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(report: () => void) {
        reports.push(report)
      }
      observe() {}
      disconnect = disconnect
    },
  )
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(100)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(() => 100 - gutter())
}

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('watchScrollbarWidth', () => {
  it.each([
    { name: 'an overlay scrollbar', from: 0, to: 15 },
    { name: 'a scrollbar with its own width', from: 15, to: 0 },
  ])('follows $name changing style under the running app', ({ from, to }) => {
    let gutter = from
    sizeProbes(() => gutter)
    const seen: number[] = []
    const stop = watchScrollbarWidth((width) => seen.push(width))

    gutter = to
    reports.forEach((report) => report())
    stop()

    expect(seen).toEqual([from, to])
    expect(disconnect).toHaveBeenCalled()
    expect(document.body.children).toHaveLength(0)
  })
})

describe('scrollbarLane', () => {
  it.each([
    { width: 0, lane: 14 },
    { width: 11, lane: 14 },
    { width: 16, lane: 16 },
  ])('is $lane for a scrollbar $width wide', ({ width, lane }) => {
    expect(scrollbarLane(width)).toBe(lane)
  })
})
