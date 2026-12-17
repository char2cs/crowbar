import { afterEach, describe, expect, it, vi } from 'vitest'
import { watchPillShape } from '@/features/agent/composer/lib/pill-shape'

let report = () => {}
let disconnected = false
class FakeResizeObserver {
  constructor(callback: () => void) {
    report = callback
  }
  observe() {}
  disconnect() {
    disconnected = true
  }
}

function mount(height: number) {
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  const pill = document.body.appendChild(document.createElement('div'))
  pill.className = 'pill'
  const box = pill.appendChild(document.createElement('div'))
  let current = height
  vi.spyOn(box, 'getBoundingClientRect').mockImplementation(
    () => ({ height: current, width: 0 }) as DOMRect,
  )
  const grow = (next: number) => {
    current = next
    report()
  }
  return { pill, box, grow }
}

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.replaceChildren()
  disconnected = false
})

describe('watchPillShape', () => {
  it.each([
    ['one line', [20], false],
    ['wrapped onto a second line', [20, 40], true],
    ['back on one line', [20, 40, 20], false],
    ['one line with a little slack', [20, 24.5], false],
    ['no layout after wrapping', [40, 0], true],
  ])('shapes the pill for a field %s', (_name, [first, ...next], multi) => {
    const { pill, box, grow } = mount(first)
    watchPillShape(box)
    next.forEach(grow)

    expect(pill.hasAttribute('data-multi')).toBe(multi)
  })

  it('stops watching when it is torn down', () => {
    const { box } = mount(20)
    watchPillShape(box)?.()

    expect(disconnected).toBe(true)
  })

  it('watches nothing outside a pill', () => {
    vi.stubGlobal('ResizeObserver', FakeResizeObserver)

    expect(watchPillShape(document.body.appendChild(document.createElement('div')))).toBeUndefined()
  })
})
