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

class ScrollBox {
  top = 0
  constructor(public max: number) {}
  read = () => this.top
  write = (value: number) => {
    this.top = Math.min(value, this.max)
  }
}

function scrollable(initialMax: number) {
  const container = document.body.appendChild(document.createElement('div'))
  const limit = new ScrollBox(initialMax)
  Object.defineProperty(container, 'scrollTop', { get: limit.read, set: limit.write })
  return { container, limit, ref: { current: container } }
}

function mount(memory: ScrollMemory, ref: { current: HTMLElement }, key: string | null = 'k') {
  return renderHook(({ size }) => usePreservedScroll(ref, key, size, memory), {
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

  it.each([
    { key: 'k', shown: 120 },
    { key: null, shown: 0 },
  ])('shows offset $shown on the first content for key $key', ({ key, shown }) => {
    const memory = new ScrollMemory()
    memory.remember('k', 120)
    const { container, ref } = scrollable(500)
    const hook = mount(memory, ref, key)

    hook.rerender({ size: 3 })

    expect(container.scrollTop).toBe(shown)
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
})
