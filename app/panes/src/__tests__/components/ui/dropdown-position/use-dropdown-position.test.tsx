import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useDropdownPosition } from '@/components/ui/dropdown-position/use-dropdown-position'

const MENU_WIDTH = 100
const MENU_HEIGHT = 50

type Rect = { bottom: number; left: number; right: number; top: number }

function makeMenu() {
  const menu = document.createElement('div')
  menu.getBoundingClientRect = () =>
    ({ height: MENU_HEIGHT, width: MENU_WIDTH, bottom: 0, left: 0, right: 0, top: 0 }) as DOMRect

  return menu
}

function makeAnchor(rect: Rect) {
  const anchor = document.createElement('button')
  anchor.getBoundingClientRect = () => ({ ...rect, height: 0, width: 0 }) as DOMRect

  return anchor
}

type Overrides = Partial<Parameters<typeof useDropdownPosition>[0]>

function place(overrides: Overrides) {
  const menu = makeMenu()
  const menuRef = { current: menu }
  const hook = renderHook(() =>
    useDropdownPosition({
      anchorAlign: 'start',
      anchorRef: null,
      anchorSide: 'bottom',
      contentKey: '',
      isOpen: true,
      menuRef,
      point: null,
      ...overrides,
    }),
  )

  return { hook, menu }
}

describe('useDropdownPosition', () => {
  it('places the menu at a point', () => {
    const { hook, menu } = place({ point: { x: 10, y: 20 } })

    expect(menu.style.left).toBe('10px')
    expect(menu.style.top).toBe('20px')
    expect(hook.result.current).toEqual({ isPositioned: true, resolvedSide: 'bottom' })
  })

  it.each([
    ['right edge', { x: 1000, y: 20 }, '900px', '20px'],
    ['bottom edge', { x: 10, y: 750 }, '10px', '700px'],
  ])('flips the menu back from the %s', (_edge, point, left, top) => {
    const { menu } = place({ point })

    expect(menu.style.left).toBe(left)
    expect(menu.style.top).toBe(top)
  })

  it('keeps a point inside the viewport padding', () => {
    const { menu } = place({ point: { x: -50, y: -50 } })

    expect(menu.style.left).toBe('8px')
    expect(menu.style.top).toBe('8px')
  })

  it.each([
    ['start', { bottom: 120, left: 40, right: 140, top: 100 }, '40px'],
    ['end', { bottom: 120, left: 40, right: 140, top: 100 }, '40px'],
    ['end', { bottom: 120, left: 40, right: 300, top: 100 }, '200px'],
  ] as const)('aligns to the %s of its anchor', (anchorAlign, rect, left) => {
    const { menu } = place({ anchorAlign, anchorRef: { current: makeAnchor(rect) } })

    expect(menu.style.left).toBe(left)
  })

  it('opens below its anchor when there is room', () => {
    const anchor = makeAnchor({ bottom: 120, left: 40, right: 140, top: 100 })
    const { hook, menu } = place({ anchorRef: { current: anchor } })

    expect(menu.style.top).toBe('126px')
    expect(hook.result.current.resolvedSide).toBe('bottom')
  })

  it('opens above its anchor when below is cramped', () => {
    const anchor = makeAnchor({ bottom: 740, left: 40, right: 140, top: 700 })
    const { hook, menu } = place({ anchorRef: { current: anchor } })

    expect(menu.style.top).toBe('644px')
    expect(hook.result.current.resolvedSide).toBe('top')
  })

  it('prefers the top side when asked and there is room', () => {
    const anchor = makeAnchor({ bottom: 420, left: 40, right: 140, top: 400 })
    const { hook, menu } = place({ anchorRef: { current: anchor }, anchorSide: 'top' })

    expect(menu.style.top).toBe('344px')
    expect(hook.result.current.resolvedSide).toBe('top')
  })

  it('limits the menu height to the user max height', () => {
    const { menu } = place({ point: { x: 0, y: 0 }, style: { maxHeight: '200px' } })

    expect(menu.style.maxHeight).toBe('200px')
  })

  it('locks the natural width unless a width is given', () => {
    const fixed = place({ point: { x: 0, y: 0 }, style: { width: 300 } })
    const natural = place({ point: { x: 0, y: 0 } })

    expect(fixed.menu.style.width).toBe('')
    expect(natural.menu.style.width).toBe('100px')
  })

  it('does nothing while closed', () => {
    const { hook, menu } = place({ isOpen: false, point: { x: 10, y: 20 } })

    expect(menu.style.left).toBe('')
    expect(hook.result.current.isPositioned).toBe(false)
  })

  it('does nothing without an anchor or a point', () => {
    const { hook } = place({})

    expect(hook.result.current.isPositioned).toBe(false)
  })

  it('forgets its position and releases the width once closed', () => {
    const { hook, menu } = place({ point: { x: 10, y: 20 } })

    hook.unmount()

    expect(menu.style.width).toBe('')
  })

  it('places again when the window is resized', () => {
    const { menu } = place({ point: { x: 10, y: 20 } })
    menu.style.left = '0px'

    window.dispatchEvent(new Event('resize'))

    expect(menu.style.left).toBe('10px')
  })
})
