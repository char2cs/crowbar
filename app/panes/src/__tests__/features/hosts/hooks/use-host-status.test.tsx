import { act, renderHook } from '@testing-library/react'
import { createElement, type ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import {
  HostViewsContext,
  useHostDotState,
  useHostView,
} from '@/features/hosts/hooks/use-host-status'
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
})

afterEach(() => {
  destroyHostRuntime('h1')
  resetHostWorld()
})

describe('useHostDotState', () => {
  it.each([
    ['unknown', undefined, 'unknown'],
    ['up', 'connected', 'up'],
    ['up', 'disconnected', 'no-live-stream'],
    ['down', 'disconnected', 'down'],
  ] as const)('a %s host whose stream is %s reads as %s', (status, stream, expected) => {
    getOrCreateHostRuntime('h1').getState().setStatus(status)
    useConnectionStore.setState({ hostStreams: stream ? { h1: stream } : {} })
    const { result } = renderHook(() => useHostDotState('h1'))
    expect(result.current).toBe(expected)
  })

  it('follows the host runtime as its status changes', () => {
    const runtime = getOrCreateHostRuntime('h1')
    const { result } = renderHook(() => useHostDotState('h1'))
    expect(result.current).toBe('unknown')
    act(() => runtime.getState().setStatus('up'))
    expect(result.current).toBe('up')
  })
})

describe('useHostView', () => {
  it.each([
    ['a paired host', 'h1', 'Homelab', 'unknown'],
    ['the local host', 'local', 'Local', 'unknown'],
    ['an unknown host', 'gone', undefined, 'not-available'],
  ])('shows %s by name and state', (_name, hostId, name, state) => {
    const { result } = renderHook(() => useHostView(hostId))
    expect(result.current).toEqual({ name, state })
  })

  it('prefers the views given by a provider', () => {
    const views = new Map([['h1', { name: 'Given', state: 'up' as const }]])
    const wrapper = ({ children }: { children: ReactNode }) =>
      createElement(HostViewsContext, { value: views }, children)
    const { result } = renderHook(() => useHostView('h1'), { wrapper })
    expect(result.current).toEqual({ name: 'Given', state: 'up' })
  })
})
