import { afterEach, describe, expect, it, vi } from 'vitest'
import { measureScrollbarWidth } from '@/features/agent/chat/lib/scrollbar-width'

afterEach(() => vi.restoreAllMocks())

function sizeProbes(offsetWidth: number, clientWidth: number) {
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(offsetWidth)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(clientWidth)
}

describe('measureScrollbarWidth', () => {
  it.each([
    { offsetWidth: 115, clientWidth: 100, width: 15 },
    { offsetWidth: 100, clientWidth: 100, width: 0 },
  ])('measures $width for a probe $offsetWidth wide with $clientWidth usable', (sizes) => {
    sizeProbes(sizes.offsetWidth, sizes.clientWidth)
    expect(measureScrollbarWidth()).toBe(sizes.width)
  })

  it('leaves nothing behind in the page', () => {
    sizeProbes(115, 100)
    measureScrollbarWidth()
    expect(document.body.children).toHaveLength(0)
  })

  it('measures again each time, so a changed scrollbar setting shows up', () => {
    sizeProbes(115, 100)
    expect(measureScrollbarWidth()).toBe(15)
    sizeProbes(108, 100)
    expect(measureScrollbarWidth()).toBe(8)
  })
})
