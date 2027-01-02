import { describe, expect, it, vi } from 'vitest'

const sources = () => ({
  hostIds: () => ['h1'],
  hasPairedRemote: () => true,
  hasLocalDaemon: () => false,
  statusOf: () => 'up',
  subscribeHosts: () => () => undefined,
  subscribeStatuses: () => () => undefined,
  recalledThread: () => null,
})

describe('host sources', () => {
  it('refuses to answer before a feature registers them', async () => {
    vi.resetModules()
    const fresh = await import('@/lib/host/host-sources')
    expect(() => fresh.hostSources()).toThrow('host sources are not registered')
  })

  it('answers with the registered sources, the latest registration winning', async () => {
    vi.resetModules()
    const fresh = await import('@/lib/host/host-sources')
    fresh.registerHostSources({ ...sources(), hostIds: () => ['old'] })
    fresh.registerHostSources(sources())
    expect(fresh.hostSources().hostIds()).toEqual(['h1'])
  })
})
