import { describe, expect, it, vi } from 'vitest'
import {
  allItems,
  filterItems,
  filterSections,
  handleMenuKeyDown,
} from '@/components/ui/dropdown-position/dropdown-navigation'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'

const apple: MenuItem = { id: 'a', label: 'Apple', onClick: vi.fn() }
const banana: MenuItem = { id: 'b', label: 'Banana', onClick: vi.fn() }
const rule: MenuItem = { id: 'r', label: '', separator: true, onClick: vi.fn() }

function keyEvent(key: string) {
  return { key, preventDefault: vi.fn() } as unknown as React.KeyboardEvent
}

describe('allItems', () => {
  it.each([
    ['flat items', { items: [apple] }, [apple]],
    [
      'flattened sections',
      { sections: [{ items: [apple] }, { items: [banana] }] },
      [apple, banana],
    ],
    ['nothing', {}, []],
  ])('returns %s', (_name, props, expected) => {
    expect(allItems(props as never)).toEqual(expected)
  })
})

describe('filterItems', () => {
  it.each([
    ['', [apple, banana]],
    ['   ', [apple, banana]],
    ['app', [apple]],
    ['zzz', []],
  ])('filters by query %j', (query, expected) => {
    expect(filterItems([apple, banana, rule], query).filter((item) => !item.separator)).toEqual(
      expected,
    )
  })
})

describe('filterSections', () => {
  it('drops sections that end up empty', () => {
    const sections = [
      { id: 's1', items: [apple] },
      { id: 's2', items: [banana] },
    ]

    expect(filterSections(sections as never, 'ban')).toEqual([sections[1]])
  })
})

describe('handleMenuKeyDown', () => {
  it.each([
    ['ArrowDown', 0, 1],
    ['ArrowDown', 1, 0],
    ['ArrowUp', 0, 1],
    ['Home', 1, 0],
    ['End', 0, 1],
  ])('%s from %i moves focus to %i', (key, from, to) => {
    const setFocusIndex = vi.fn((update: (n: number) => number) => update(from))
    const event = keyEvent(key)

    handleMenuKeyDown(event, {
      items: [apple, banana],
      focusIndex: from,
      setFocusIndex: setFocusIndex as never,
      onSelect: undefined,
    })

    expect(event.preventDefault).toHaveBeenCalled()
    expect(setFocusIndex.mock.results[0].value).toBe(to)
  })

  it('does nothing when there is nothing focusable', () => {
    const setFocusIndex = vi.fn()

    handleMenuKeyDown(keyEvent('ArrowDown'), {
      items: [rule],
      focusIndex: 0,
      setFocusIndex,
      onSelect: undefined,
    })

    expect(setFocusIndex).not.toHaveBeenCalled()
  })
})
