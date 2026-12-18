import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { observePaneLayout } from '@/features/editor/lib/pane/observe-pane-layout'

const observers: { notify: () => void; disconnect: ReturnType<typeof vi.fn> }[] = []

class FakeResizeObserver {
  disconnect = vi.fn()

  constructor(private readonly callback: () => void) {
    observers.push({ notify: () => this.callback(), disconnect: this.disconnect })
  }

  observe() {}
}

const root = () => document.documentElement
const nextFrame = () => vi.advanceTimersToNextFrame()

beforeEach(() => {
  observers.length = 0
  vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame'] })
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  root().removeAttribute('data-pane-resizing')
})

describe('observePaneLayout', () => {
  it('lays out on the next frame and clears its mark one frame later', () => {
    const layout = vi.fn()
    observePaneLayout(layout, document.createElement('div'))

    observers[0]!.notify()
    expect(root().getAttribute('data-editor-layout')).toBe('1')
    expect(layout).not.toHaveBeenCalled()

    nextFrame()
    expect(layout).toHaveBeenCalledTimes(1)
    nextFrame()
    expect(root().hasAttribute('data-editor-layout')).toBe(false)
  })

  it.each([1, 2, 5])('lays out once for %d resizes within a frame', (resizes) => {
    const layout = vi.fn()
    observePaneLayout(layout, document.createElement('div'))

    for (let i = 0; i < resizes; i++) observers[0]!.notify()
    nextFrame()

    expect(layout).toHaveBeenCalledTimes(1)
  })

  it('waits for the pane resize to end before laying out', () => {
    const layout = vi.fn()
    observePaneLayout(layout, document.createElement('div'))
    root().setAttribute('data-pane-resizing', '')

    observers[0]!.notify()
    nextFrame()
    expect(layout).not.toHaveBeenCalled()

    window.dispatchEvent(new Event('pane-resize-end'))
    nextFrame()
    expect(layout).toHaveBeenCalledTimes(1)
  })

  it('does nothing at the end of a resize that changed nothing', () => {
    const layout = vi.fn()
    observePaneLayout(layout, document.createElement('div'))

    window.dispatchEvent(new Event('pane-resize-end'))
    nextFrame()

    expect(layout).not.toHaveBeenCalled()
  })

  it('stops observing, drops a pending layout and clears the mark when disposed', () => {
    const layout = vi.fn()
    const dispose = observePaneLayout(layout, document.createElement('div'))
    observers[0]!.notify()

    dispose()
    nextFrame()

    expect(observers[0]!.disconnect).toHaveBeenCalledTimes(1)
    expect(layout).not.toHaveBeenCalled()
    expect(root().hasAttribute('data-editor-layout')).toBe(false)
  })
})
