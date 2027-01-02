import { beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => vi.resetModules())

describe('host ports', () => {
  it('refuses to be read before an entry binds core', async () => {
    const { hostPorts } = await import('@/core/stream/host-ports')
    expect(() => hostPorts()).toThrow('core is not bound: no host ports')
  })

  it('hands core the ports the entry bound', async () => {
    const { bindHostPorts, hostPorts } = await import('@/core/stream/host-ports')
    const ports = {
      isLocalHost: () => true,
      mayDial: () => true,
      hasLocalDaemon: () => true,
      onHostReady: () => () => undefined,
      isHostLost: () => false,
      onHostLost: () => () => undefined,
      onHostOutdated: () => () => undefined,
    }
    bindHostPorts(ports)
    expect(hostPorts()).toBe(ports)
  })
})
