import { pairRemoteHost } from '@/__tests__/__fixtures__/entities/remote-host'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { hostPorts } from '@/features/hosts/lib/transport/ws-host-ports'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
beforeEach(() => {
  useHostConfigStore.setState(useHostConfigStore.getInitialState())
})

describe('hostPorts', () => {
  it('knows the local host and dials it always', () => {
    expect(hostPorts.isLocalHost(LOCAL_HOST.id)).toBe(true)
    expect(hostPorts.isLocalHost('box')).toBe(false)
    expect(hostPorts.mayDial(LOCAL_HOST.id)).toBe(true)
  })

  it.each([
    ['up', true],
    ['unknown', false],
    ['probing', false],
    ['down', false],
    ['needs-repair', false],
    ['update-required', false],
  ] as const)('dials a paired host that is %s: %s', (status, dials) => {
    pairRemoteHost('box')
    getOrCreateHostRuntime('box').getState().setStatus(status)
    expect(hostPorts.mayDial('box')).toBe(dials)
    destroyHostRuntime('box')
  })

  it('tells a watcher when a host is lost, and not while it is only being looked for', () => {
    const lost = vi.fn()
    const stop = hostPorts.onHostLost('box', lost)
    for (const status of ['probing', 'up', 'down'] as const) {
      getOrCreateHostRuntime('box').getState().setStatus(status)
      expect(hostPorts.isHostLost('box')).toBe(status === 'down')
    }
    expect(lost).toHaveBeenCalledOnce()
    stop()
    destroyHostRuntime('box')
  })

  it('does not dial a remote host nobody paired', () => {
    expect(hostPorts.mayDial('box')).toBe(false)
  })

  it('tells a watcher when a host comes to need an update, once each time', () => {
    const outdated = vi.fn()
    const stop = hostPorts.onHostOutdated('box', outdated)
    const set = getOrCreateHostRuntime('box').getState().setStatus
    for (const status of ['up', 'update-required', 'update-required', 'up'] as const) {
      getOrCreateHostRuntime('box').getState().setStatus(status)
    }
    set('update-required')
    expect(outdated).toHaveBeenCalledTimes(2)
    stop()
    destroyHostRuntime('box')
  })
})
