import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ScrollMemory } from '@/review/components/diff/scroll-memory'
import { usePreservedScroll } from '@/review/components/diff/use-preserved-scroll'

class FakeResizeObserver {
  static instances: FakeResizeObserver[] = []
  observe = vi.fn()
  disconnect = vi.fn()
  constructor(readonly callback: () => void) {
    FakeResizeObserver.instances.push(this)
  }
}

function scrollable(initialMax: number) {
  const container = document.body.appendChild(document.createElement('div'))
  const limit = { max: initialMax }
  let top = 0
  Object.defineProperty(container, 'scrollTop', {
    get: () => top,
    set: (value: number) => {
      top = Math.min(value, limit.max)
    },
  })
  return { container, limit, ref: { current: container } }
}

function mount(memory: ScrollMemory, ref: { current: HTMLElement }) {
  return renderHook(({ size }) => usePreservedScroll(ref, 'k', size, memory), {
    initialProps: { size: 0 },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
  FakeResizeObserver.instances = []
  document.body.replaceChildren()
})

describe('usePreservedScroll', () => {
  it('restores the remembered offset once the content is there and remembers later scrolling', () => {
    const memory = new ScrollMemory()
    memory.remember('k', 120)
    const { container, ref } = scrollable(500)
    const hook = mount(memory, ref)
    expect(container.scrollTop).toBe(0)

    hook.rerender({ size: 3 })
    container.scrollTop = 200
    container.dispatchEvent(new Event('scroll'))

    expect(memory.recall('k')).toBe(200)
  })

  it('shows the remembered offset on the first content', () => {
    const memory = new ScrollMemory()
    memory.remember('k', 120)
    const { container, ref } = scrollable(500)
    const hook = mount(memory, ref)

    hook.rerender({ size: 3 })

    expect(container.scrollTop).toBe(120)
  })

  it('keeps chasing the offset while the content grows and does not forget it meanwhile', () => {
    vi.stubGlobal('ResizeObserver', FakeResizeObserver)
    const memory = new ScrollMemory()
    memory.remember('k', 300)
    const { container, limit, ref } = scrollable(50)
    const hook = mount(memory, ref)

    hook.rerender({ size: 3 })
    container.dispatchEvent(new Event('scroll'))
    expect(memory.recall('k')).toBe(300)
    limit.max = 1000
    const [observer] = FakeResizeObserver.instances
    observer.callback()

    expect(container.scrollTop).toBe(300)
    expect(observer.disconnect).toHaveBeenCalled()
  })

  it('does nothing without a key', () => {
    const memory = new ScrollMemory()
    memory.remember('k', 120)
    const { container, ref } = scrollable(500)

    renderHook(() => usePreservedScroll(ref, null, 3, memory))

    expect(container.scrollTop).toBe(0)
  })
})
