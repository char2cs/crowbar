import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => vi.resetModules())
afterEach(() => vi.restoreAllMocks())

function sizeProbes(offsetWidth: number, clientWidth: number) {
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(offsetWidth)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(clientWidth)
}

async function loadMeasure() {
  return (await import('@/features/agent/chat/lib/scrollbar-width')).measureScrollbarWidth
}

describe('measureScrollbarWidth', () => {
  it.each([
    { offsetWidth: 115, clientWidth: 100, width: 15 },
    { offsetWidth: 100, clientWidth: 100, width: 0 },
  ])('measures $width for a probe $offsetWidth wide with $clientWidth usable', async (sizes) => {
    sizeProbes(sizes.offsetWidth, sizes.clientWidth)
    const measure = await loadMeasure()
    expect(measure()).toBe(sizes.width)
  })

  it('leaves nothing behind in the page', async () => {
    sizeProbes(115, 100)
    const measure = await loadMeasure()
    measure()
    expect(document.body.children).toHaveLength(0)
  })

  it('measures once and keeps the width', async () => {
    sizeProbes(115, 100)
    const measure = await loadMeasure()
    expect(measure()).toBe(15)
    sizeProbes(108, 100)
    expect(measure()).toBe(15)
  })

  it('measures again while the scrollbar is overlaid and takes no width', async () => {
    sizeProbes(100, 100)
    const measure = await loadMeasure()
    expect(measure()).toBe(0)
    sizeProbes(108, 100)
    expect(measure()).toBe(8)
  })
})
