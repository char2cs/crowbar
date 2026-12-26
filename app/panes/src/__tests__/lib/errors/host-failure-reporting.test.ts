import { describe, expect, it, vi } from 'vitest'

describe('host failure reporting', () => {
  it('words nothing and notes nothing until a feature registers', async () => {
    vi.resetModules()
    const fresh = await import('@/lib/errors/host-failure-reporting')
    const reporting = fresh.hostFailureReporting()
    expect([reporting.words(new Error('x')), reporting.note(new Error('x'))]).toEqual([
      null,
      undefined,
    ])
  })

  it('hands every failure to the registered reporting', async () => {
    vi.resetModules()
    const fresh = await import('@/lib/errors/host-failure-reporting')
    const note = vi.fn()
    fresh.registerHostFailureReporting({ words: () => 'said', note })
    const error = new Error('x')
    fresh.hostFailureReporting().note(error)
    expect(fresh.hostFailureReporting().words(error)).toBe('said')
    expect(note).toHaveBeenCalledExactlyOnceWith(error)
  })
})
