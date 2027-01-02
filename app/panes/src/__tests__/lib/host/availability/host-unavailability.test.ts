import { knowThread, resetKnownThreads } from '@/__tests__/__fixtures__/workspace/known-threads'
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { reconnectStream } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { hostUnavailability } from '@/lib/host/host-resolve'
import { useHostUnavailable } from '@/lib/host/availability/host-unavailability'
import {
  markProjectsSynced,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'
import type { Host } from '@/features/hosts/types/host'
import type { HostedSpace } from '@/core/entities/hosted-space'

const host = (id: string): Host => ({
  id,
  name: id,
  endpoint: `${id}.example:3737`,
  pairedFingerprint: 'SHA256:aaaa',
  clientId: `client-${id}`,
})

const project = (id: string, hostId: string): HostedSpace => ({
  id,
  name: id,
  root: `/work/${id}`,
  order: 0,
  hostId,
})

function configureHosts(...ids: string[]): void {
  useHostConfigStore.setState((s) => ({
    hosts: ids.map(host),
    remoteEverPaired: s.remoteEverPaired || ids.length > 0,
  }))
}

function loadProjects(...projects: HostedSpace[]): void {
  seedProjects(projects)
}

function recordScope(wsId: string, projectId: string): void {
  knowThread({ projectId, repoId: `repo-of-${projectId}`, wsId })
}

function setStatus(hostId: string, status: HostStatus): void {
  getOrCreateHostRuntime(hostId).getState().setStatus(status)
}

beforeEach(() => {
  useHostConfigStore.setState({ hosts: [], remoteEverPaired: false })
  resetEntities()
  resetKnownThreads()
})

afterEach(() => {
  destroyHostRuntime('host-1')
  destroyHostRuntime('host-2')
})

describe('a host that will not resolve', () => {
  it("reads a removed host's project as missing: its rows leave with it", () => {
    configureHosts('host-1')
    loadProjects(project('p-remote', 'host-1'))
    const { result } = renderHook(() => useHostUnavailable({ projectId: 'p-remote' }))
    expect(result.current).toBeNull()
    act(() => configureHosts())
    expect(result.current).toBe('project-missing')
  })

  it.each([
    {
      title: 'is never unavailable for an install that cannot hold a remote project',
      key: { projectId: 'p-unknown' },
    },
    { title: 'has nothing to wait on without a key, however final the list', key: null },
  ])('$title', ({ key }) => {
    loadProjects(project('p-local', 'local'))
    const { result } = renderHook(() => useHostUnavailable(key))
    expect(result.current).toBeNull()
  })

  it('keeps waiting on a project no row holds while a paired host may hold it', () => {
    configureHosts('host-1')
    setStatus('host-1', 'up')
    loadProjects(project('p-local', 'local'))
    expect(hostUnavailability({ projectId: 'p-elsewhere' })).toBeNull()
  })

  it('says a pane is waiting only on hosts that do not answer', () => {
    configureHosts('host-1')
    setStatus('host-1', 'down')
    loadProjects(project('p-local', 'local'))
    recordScope('ws-1', 'p-elsewhere')
    const { result } = renderHook(() => useHostUnavailable({ wsId: 'ws-1' }))
    expect(result.current).toBe('host-unavailable')
    act(() => setStatus('host-1', 'up'))
    expect(result.current).toBeNull()
  })

  it('ends the wait on a host that answers but whose lists never get across', () => {
    configureHosts('host-1')
    setStatus('host-1', 'up')
    const { result } = renderHook(() => useHostUnavailable({ wsId: 'ws-1' }))

    act(() => reconnectStream('host-1'))
    expect(result.current).toBeNull()
    act(() => reconnectStream('host-1'))
    expect(result.current).toBe('host-unavailable')

    act(() => loadProjects(project('p-remote', 'host-1')))
    act(() => markProjectsSynced('host-1'))
    expect(result.current).toBeNull()
  })
})
