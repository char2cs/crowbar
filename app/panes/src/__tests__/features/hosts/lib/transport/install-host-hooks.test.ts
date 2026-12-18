import { beforeEach, describe, expect, it } from 'vitest'
import { installHostHooks } from '@/features/hosts/lib/transport/install-host-hooks'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { getOrCreateHostRuntime } from '@/features/hosts/stores/host-runtime-registry'
import { hostSources } from '@/lib/host/host-sources'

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

function hostsAddedThenRemoved(): number {
  let calls = 0
  const stop = hostSources().subscribeHosts(() => calls++)
  useHostConfigStore.getState().addHost(host)
  stop()
  useHostConfigStore.getState().removeHost('h1')
  return calls
}

describe('installHostHooks', () => {
  it.each([
    [
      'lists no hosts and no paired remote before any is configured',
      () => [hostSources().hostIds(), hostSources().hasPairedRemote()],
      [[], false],
    ],
    [
      'lists the configured hosts and that a remote was paired',
      () => {
        useHostConfigStore.getState().addHost(host)
        return [hostSources().hostIds(), hostSources().hasPairedRemote()]
      },
      [['h1'], true],
    ],
    [
      'reports no status before the host runtime exists',
      () => hostSources().statusOf('h1'),
      undefined,
    ],
    [
      'reports the runtime status of a host once its runtime exists',
      () => {
        getOrCreateHostRuntime('h1').getState().setStatus('down')
        return hostSources().statusOf('h1')
      },
      'down',
    ],
    ['notifies subscribers of host changes until they stop', hostsAddedThenRemoved, 1],
  ])('%s', (_, observe, expected) => {
    expect(observe()).toEqual(expected)
  })
})
