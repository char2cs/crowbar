import { describe, it, expect, vi } from 'vitest'
import { pollUntilResizeSettles, watchDevicePixelRatio } from '@/features/terminal/lib/xterm/refit'

class FakeRaf {
  private nextId = 1
  private readonly scheduled = new Map<number, () => void>()

  readonly requestFrame = (cb: () => void) => {
    const id = this.nextId++
    this.scheduled.set(id, cb)
    return id
  }

  readonly cancelFrame = (id: number) => {
    this.scheduled.delete(id)
  }

  flush() {
    const batch = [...this.scheduled.values()]
    this.scheduled.clear()
    for (const cb of batch) cb()
  }

  pending() {
    return this.scheduled.size
  }
}

const makeFakeRaf = () => new FakeRaf()

describe('pollUntilResizeSettles', () => {
  it('defers while resizing, then fires onSettled exactly once when the drag ends', () => {
    const raf = makeFakeRaf()
    let resizing = true
    const onSettled = vi.fn()

    pollUntilResizeSettles({
      isResizing: () => resizing,
      onSettled,
      requestFrame: raf.requestFrame,
      cancelFrame: raf.cancelFrame,
    })

    raf.flush()
    raf.flush()
    expect(onSettled).not.toHaveBeenCalled()
    expect(raf.pending()).toBe(1)

    resizing = false
    raf.flush()
    expect(onSettled).toHaveBeenCalledTimes(1)
    expect(raf.pending()).toBe(0)

    raf.flush()
    expect(onSettled).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['has already ended', false, 1],
    ['is still going', true, 0],
  ])(
    'after the first frame, when the drag %s, onSettled ran %i times',
    (_case, resizing, calls) => {
      const raf = makeFakeRaf()
      const onSettled = vi.fn()

      pollUntilResizeSettles({
        isResizing: () => resizing,
        onSettled,
        requestFrame: raf.requestFrame,
        cancelFrame: raf.cancelFrame,
      })

      raf.flush()
      expect(onSettled).toHaveBeenCalledTimes(calls)
    },
  )

  it('cancel stops the poll and guarantees onSettled never fires', () => {
    const raf = makeFakeRaf()
    let resizing = true
    const onSettled = vi.fn()

    const cancel = pollUntilResizeSettles({
      isResizing: () => resizing,
      onSettled,
      requestFrame: raf.requestFrame,
      cancelFrame: raf.cancelFrame,
    })

    raf.flush()
    expect(raf.pending()).toBe(1)

    cancel()
    expect(raf.pending()).toBe(0)

    resizing = false
    raf.flush()
    expect(onSettled).not.toHaveBeenCalled()
  })
})

class FakeMedia {
  readonly queries: Array<Set<() => void>> = []

  readonly matchMedia = (media: string) => {
    const listeners = new Set<() => void>()
    this.queries.push(listeners)
    const addEventListener = (_: string, cb: () => void) => listeners.add(cb)
    const removeEventListener = (_: string, cb: () => void) => listeners.delete(cb)
    return { media, addEventListener, removeEventListener } as unknown as MediaQueryList
  }

  live() {
    return this.queries.reduce((n, listeners) => n + listeners.size, 0)
  }

  flip() {
    for (const cb of [...this.queries[this.queries.length - 1]]) cb()
  }
}

describe('watchDevicePixelRatio', () => {
  it('re-arms at the new ratio on each flip, holding one listener, and releases it', () => {
    const media = new FakeMedia()
    const spy = vi.spyOn(window, 'matchMedia').mockImplementation(media.matchMedia)
    const onChange = vi.fn()

    const stop = watchDevicePixelRatio(onChange)
    expect(media.live()).toBe(1)

    media.flip()
    media.flip()
    expect(onChange).toHaveBeenCalledTimes(2)
    expect(media.queries).toHaveLength(3)
    expect(media.live()).toBe(1)

    stop()
    expect(media.live()).toBe(0)
    spy.mockRestore()
  })
})
