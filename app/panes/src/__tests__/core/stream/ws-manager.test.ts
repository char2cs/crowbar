import { beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => vi.resetModules())

describe('wsManager', () => {
  it('asks the ports the entry bound before it dials a host', async () => {
    const { bindHostPorts } = await import('@/core/stream/host-ports')
    const { wsManager } = await import('@/core/stream/ws-manager')
    const mayDial = vi.fn(() => false)
    bindHostPorts({
      isLocalHost: () => false,
      mayDial,
      hasLocalDaemon: () => true,
      onHostReady: () => () => undefined,
      isHostLost: () => false,
      onHostLost: () => () => undefined,
      onHostOutdated: () => () => undefined,
    })
    const { qualify } = await import('@/lib/host/host-path')
    const stop = wsManager.subscribe(qualify('devbox', '/v1/events'), () => undefined)
    expect(mayDial).toHaveBeenCalledWith('devbox')
    stop()
  })
})
