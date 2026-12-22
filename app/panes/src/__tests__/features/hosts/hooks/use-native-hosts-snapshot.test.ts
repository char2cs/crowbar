import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/hosts/lib/pairing/host-revoke', () => ({ revokeHost: vi.fn() }))

import { revokeHost } from '@/features/hosts/lib/pairing/host-revoke'
import { useNativeHostsSnapshot } from '@/features/hosts/hooks/use-native-hosts-snapshot'
import {
  destroyHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/stores/host-runtime-registry'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

beforeEach(() => {
  useConnectionStore.setState(useConnectionStore.getInitialState())
  resetHostWorld()
  pairRemoteHost('h1', 'Homelab')
  vi.mocked(revokeHost).mockReset()
})

afterEach(() => {
  destroyHostRuntime('h1')
  resetHostWorld()
})

describe('useNativeHostsSnapshot', () => {
  it('lists the paired hosts with their state and the shown host', () => {
    const { result } = renderHook(() => useNativeHostsSnapshot('h1'))
    expect(result.current.snapshot).toEqual({
      hosts: [{ id: 'h1', name: 'Homelab', endpoint: 'h1.example:3737', state: 'unknown' }],
      revoking: [],
      shownHost: 'h1',
    })
  })

  it.each([
    ['up with a live stream', 'up', 'connected', 'up'],
    ['up without a live stream', 'up', 'disconnected', 'no-live-stream'],
    ['down', 'down', 'disconnected', 'down'],
  ] as const)('a host that is %s shows as %s', (_name, status, stream, expected) => {
    getOrCreateHostRuntime('h1').getState().setStatus(status)
    useConnectionStore.setState({ hostStreams: { h1: stream } })
    const { result } = renderHook(() => useNativeHostsSnapshot(null))
    expect(result.current.snapshot.hosts[0].state).toBe(expected)
  })

  it('follows a host status change', () => {
    const runtime = getOrCreateHostRuntime('h1')
    const { result } = renderHook(() => useNativeHostsSnapshot(null))
    act(() => runtime.getState().setStatus('up'))
    expect(result.current.snapshot.hosts[0].state).toBe('up')
  })

  it('marks a host as revoking until the revoke settles', async () => {
    let settle: (revoked: boolean) => void = () => undefined
    vi.mocked(revokeHost).mockReturnValue(new Promise((resolve) => (settle = resolve)))
    const { result } = renderHook(() => useNativeHostsSnapshot(null))
    act(() => result.current.revoke('h1'))
    expect(result.current.snapshot.revoking).toEqual(['h1'])
    act(() => result.current.revoke('h1'))
    expect(revokeHost).toHaveBeenCalledOnce()
    await act(async () => settle(true))
    expect(result.current.snapshot.revoking).toEqual([])
  })

  it('ignores a revoke for a host that is not paired', () => {
    const { result } = renderHook(() => useNativeHostsSnapshot(null))
    act(() => result.current.revoke('gone'))
    expect(revokeHost).not.toHaveBeenCalled()
  })
})
