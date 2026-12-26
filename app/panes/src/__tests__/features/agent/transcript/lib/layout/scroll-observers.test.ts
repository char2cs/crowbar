import { describe, expect, it, vi } from 'vitest'
import type { VirtualItem } from '@tanstack/react-virtual'
import {
  keepsRowsStill,
  measureRow,
  observeScrollOffsetFor,
  pinFloor,
} from '@/features/agent/transcript/lib/layout/scroll-observers'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/layout/row-virtualizer'

const virtualizer = (parts: object) => parts as unknown as RowVirtualizer
const item = (parts: Partial<VirtualItem>) =>
  ({ key: 'a', start: 0, end: 10, ...parts }) as VirtualItem

describe('pinFloor', () => {
  it.each([
    { start: 500, viewport: 300, header: 40, floor: 760 },
    { start: 0, viewport: 100, header: 400, floor: 0 },
  ])('puts the floor at $floor', ({ start, viewport, header, floor }) => {
    expect(pinFloor(start, viewport, header)).toBe(floor)
  })
})

describe('keepsRowsStill', () => {
  const scrolled = (sizes: string[], direction: 'forward' | 'backward' = 'forward') =>
    virtualizer({
      scrollOffset: 100,
      scrollAdjustments: 20,
      scrollDirection: direction,
      itemSizeCache: new Map(sizes.map((key) => [key, 10])),
    })

  it.each([
    {
      name: 'while the bottom is held',
      held: true,
      row: item({ start: 0 }),
      sizes: [],
      keeps: false,
    },
    {
      name: 'an unmeasured row above the view',
      held: false,
      row: item({ start: 50 }),
      sizes: [],
      keeps: true,
    },
    {
      name: 'an unmeasured row below the view',
      held: false,
      row: item({ start: 150 }),
      sizes: [],
      keeps: false,
    },
    {
      name: 'a measured row above the view',
      held: false,
      row: item({ end: 100 }),
      sizes: ['a'],
      keeps: true,
    },
    {
      name: 'a measured row inside the view',
      held: false,
      row: item({ end: 200 }),
      sizes: ['a'],
      keeps: false,
    },
  ])('answers $keeps for $name', ({ held, row, sizes, keeps }) => {
    const keep = keepsRowsStill(() => held)
    expect(keep(row, 0, scrolled(sizes))).toBe(keeps)
  })

  it('does not keep a measured row above the view when scrolling backward', () => {
    const keep = keepsRowsStill(() => false)
    expect(keep(item({ end: 100 }), 0, scrolled(['a'], 'backward'))).toBe(false)
  })
})

describe('measureRow', () => {
  it('falls back to the remembered size for a row with no layout', () => {
    const el = document.createElement('div')
    const instance = virtualizer({
      options: { getItemKey: () => 'a' },
      indexFromElement: () => 0,
      itemSizeCache: new Map([['a', 44]]),
    })
    expect(measureRow(el, undefined, instance)).toBe(44)
  })
})

describe('observeScrollOffsetFor', () => {
  it('hands out a reporter while observing and takes it back when stopped', () => {
    const hear = vi.fn()
    const element = document.createElement('div')
    const instance = virtualizer({
      scrollElement: element,
      targetWindow: window,
      options: { isScrollingResetDelay: 100, horizontal: false },
    })
    const cb = vi.fn()
    const stop = observeScrollOffsetFor(hear)(instance, cb)
    hear.mock.calls[0]?.[0](12)
    expect(cb).toHaveBeenCalledWith(12, false)
    stop?.()
    expect(hear).toHaveBeenLastCalledWith(null)
  })

  it('observes nothing without a scroll element', () => {
    const hear = vi.fn()
    expect(
      observeScrollOffsetFor(hear)(virtualizer({ scrollElement: null }), vi.fn()),
    ).toBeUndefined()
    expect(hear).not.toHaveBeenCalled()
  })
})
