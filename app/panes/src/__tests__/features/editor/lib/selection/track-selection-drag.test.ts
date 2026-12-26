import { afterEach, describe, expect, it, vi } from 'vitest'
import { isSelectionDragging } from '@/features/editor/lib/selection/selection-drag'
import { trackSelectionDrag } from '@/features/editor/lib/selection/track-selection-drag'

const press = (target: EventTarget, button: number) =>
  target.dispatchEvent(new MouseEvent('pointerdown', { button, bubbles: true }))

const release = (type: 'pointerup' | 'pointercancel') => window.dispatchEvent(new MouseEvent(type))

afterEach(() => document.body.replaceChildren())

describe('trackSelectionDrag', () => {
  it.each([
    ['primary press then pointerup', 0, 'pointerup', true],
    ['primary press then pointercancel', 0, 'pointercancel', true],
    ['secondary press then pointerup', 2, 'pointerup', false],
  ] as const)('%s', (_name, button, ending, dragged) => {
    const container = document.createElement('div')
    const onRelease = vi.fn()
    const stop = trackSelectionDrag(container, onRelease)

    press(container, button)
    expect(isSelectionDragging()).toBe(dragged)
    release(ending)

    expect(isSelectionDragging()).toBe(false)
    expect(onRelease).toHaveBeenCalledTimes(dragged ? 1 : 0)
    stop()
  })

  it('releases a drag still held when the tracking stops', () => {
    const container = document.createElement('div')
    const stop = trackSelectionDrag(container, vi.fn())

    press(container, 0)
    stop()

    expect(isSelectionDragging()).toBe(false)
  })

  it('ignores presses after the tracking stops', () => {
    const container = document.createElement('div')
    trackSelectionDrag(container, vi.fn())()

    press(container, 0)

    expect(isSelectionDragging()).toBe(false)
  })
})
