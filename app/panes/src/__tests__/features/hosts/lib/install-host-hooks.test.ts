import { beforeEach, describe, expect, it } from 'vitest'
import { installHostHooks } from '@/features/hosts/lib/install-host-hooks'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { getOrCreateHostRuntime } from '@/features/hosts/stores/host-runtime-registry'
import { hostSources } from '@/lib/host-sources'

const host = {
  id: 'h1',
  name: 'Box',
  endpoint: 'box:1',
  pairedFingerprint: 'SHA256:a',
  clientId: 'c',
}

beforeEach(() => {
  useHostConfigStore.setState({ hosts: [], remoteEverPaired: false })
  installHostHooks()
})

describe('installHostHooks', () => {
  it('lists the configured hosts and whether any remote was ever paired', () => {
    expect([hostSources().hostIds(), hostSources().hasPairedRemote()]).toEqual([[], false])
    useHostConfigStore.getState().addHost(host)
    expect([hostSources().hostIds(), hostSources().hasPairedRemote()]).toEqual([['h1'], true])
  })

  it('reports the runtime status of a host once its runtime exists', () => {
    expect(hostSources().statusOf('h1')).toBeUndefined()
    getOrCreateHostRuntime('h1').getState().setStatus('down')
    expect(hostSources().statusOf('h1')).toBe('down')
  })

  it('notifies subscribers when the configured hosts change, until they stop', () => {
    let calls = 0
    const stop = hostSources().subscribeHosts(() => calls++)
    useHostConfigStore.getState().addHost(host)
    stop()
    useHostConfigStore.getState().removeHost('h1')
    expect(calls).toBe(1)
  })
})
