import { pairRemoteHost } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  destroyHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/stores/host-runtime-registry'
import { describe, it, expect, beforeEach } from 'vitest'
import { hostPorts } from '@/features/hosts/lib/transport/ws-host-ports'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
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
    ['unknown', true],
    ['down', false],
    ['needs-repair', false],
    ['update-required', false],
  ] as const)('dials a paired host that is %s: %s', (status, dials) => {
    pairRemoteHost('box')
    getOrCreateHostRuntime('box').getState().setStatus(status)
    expect(hostPorts.mayDial('box')).toBe(dials)
    destroyHostRuntime('box')
  })

  it('does not dial a remote host nobody paired', () => {
    expect(hostPorts.mayDial('box')).toBe(false)
  })
})
