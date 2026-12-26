import { afterEach, describe, expect, it, vi } from 'vitest'

type Reported = { rating: string; value: number; entries: { startTime: number }[] }

const web = vi.hoisted(() => ({ listener: undefined as undefined | ((metric: Reported) => void) }))
vi.mock('web-vitals', () => ({
  onINP: (listener: (metric: Reported) => void) => {
    web.listener = listener
  },
}))

describe('observeInteractions', () => {
  afterEach(() => {
    web.listener = undefined
    delete window.__perfLog
  })

  it('records every interaction measurement in the perf log', async () => {
    const { observeInteractions } = await import('@/lib/perf/observe-interactions')
    observeInteractions()
    await vi.waitFor(() => expect(web.listener).toBeDefined())
    web.listener?.({ rating: 'good', value: 80, entries: [{ startTime: 12 }] })
    web.listener?.({ rating: 'poor', value: 900, entries: [] })
    expect(window.__perfLog).toEqual([
      { name: 'INP:good', startTime: 12, duration: 80, entryType: 'inp' },
      { name: 'INP:poor', startTime: 0, duration: 900, entryType: 'inp' },
    ])
  })
})
