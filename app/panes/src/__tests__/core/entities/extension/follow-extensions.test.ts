import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { followExtensions } from '@/core/entities/extension/follow-extensions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { followSpaces } from '@/core/entities/entity/follow-spaces'
import {
  forgetEntities,
  projectDTO,
  putEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import {
  greetRemoteHost,
  pairRemoteHost,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { startStream } from '@/core/stream/stream'
import { getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { hostPorts } from '@/features/hosts/lib/transport/ws-host-ports'

const sockets = vi.hoisted(() => {
  const deliver = new Map<string, (frame: unknown) => void>()
  const drop = new Map<string, () => void>()
  function listen<T>(held: Map<string, T>, endpoint: string, listener: T) {
    held.set(endpoint, listener)
    return () => held.delete(endpoint)
  }
  const wsManager = {
    subscribe: (endpoint: string, cb: (frame: unknown) => void) => listen(deliver, endpoint, cb),
    send: () => {},
    onDrop: (endpoint: string, cb: () => void) => listen(drop, endpoint, cb),
  }
  return { deliver, drop, wsManager }
})

vi.mock('@/core/stream/ws-manager', () => ({ wsManager: sockets.wsManager }))
vi.mock('@/lib/ws/daemon/in-shell', () => ({ inShell: () => true }))

const CONTRIBUTIONS = '/v1/extensions/contributions'
const DECORATIONS = '/v1/spaces/s1/decorations'
const remote = (path: string) => `crowbar://h1${path}`

const asked: string[] = []
let answer: (url: string) => unknown

const catalogue = (...ids: string[]) => ({ cursor: 1, extensions: ids.map((id) => ({ id })) })
const entry = (text: string) => ({
  owner: 'git',
  targetKind: 'thread',
  targetId: 't1',
  surface: 'row.subtitle',
  items: [{ kind: 'subtitle', data: text }],
})
const snapshot = (text: string) => ({ revision: 1, entries: [entry(text)] })

const answered = (url: string) => (url.endsWith('contributions') ? catalogue('git') : snapshot(url))

const endpoint = (hostId: string) => (hostId === 'local' ? '/v1/stream' : remote('/v1/stream'))
const deliver = (hostId: string, frame: unknown) => sockets.deliver.get(endpoint(hostId))?.(frame)
const ready = (hostId: string) => deliver(hostId, { t: 'ready', epoch: 'e1' })
const synced = (hostId: string, scope: string) => deliver(hostId, { t: 'synced', scope })
const signal = (hostId: string, scope: string, kind: string) =>
  deliver(hostId, { t: 'signal', scope, kind })

const askedFor = (url: string) => asked.filter((held) => held === url).length

const subtitle = (hostId: string, spaceId = 's1') =>
  extensionStore.getState().hosts[hostId]?.spaces[spaceId]?.thread?.t1?.map((d) => d.data) ?? []

const owners = (hostId: string) =>
  extensionStore.getState().hosts[hostId]?.contributions.map((extension) => extension.id)

function listSpace(id: string, hostId = 'local'): void {
  putEntities('space', [projectDTO({ id, hostId })], hostId)
}

const stops: (() => void)[] = []

function follow(): void {
  stops.push(startStream(), followSpaces(), followExtensions())
}

function pairAndList(): void {
  pairRemoteHost('h1')
  greetRemoteHost('h1')
  follow()
  listSpace('s1')
  listSpace('s1', 'h1')
  for (const hostId of ['local', 'h1']) {
    ready(hostId)
    synced(hostId, 'spaces')
    synced(hostId, 'space:s1')
  }
}

beforeEach(() => {
  resetHostWorld()
  extensionStore.setState(extensionStore.getInitialState(), true)
  asked.length = 0
  answer = answered
  vi.stubGlobal('fetch', async (url: string) => {
    asked.push(url)
    const data = await answer(url)
    return { ok: true, status: 200, json: async () => ({ success: true, data }) }
  })
})

afterEach(() => {
  for (const stop of stops.splice(0).reverse()) stop()
  resetHostWorld()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('followExtensions', () => {
  it.each([
    {
      what: 'contributions',
      scope: 'spaces',
      change: 'extension.changed',
      url: CONTRIBUTIONS,
    },
    {
      what: 'decorations',
      scope: 'space:s1',
      change: 'decorations.changed',
      url: DECORATIONS,
    },
  ])('reads $what once $scope is heard and again on $change', async ({ scope, change, url }) => {
    follow()
    listSpace('s1')
    ready('local')
    expect(asked).toEqual([])

    synced('local', scope)
    await vi.waitFor(() => expect(asked).toEqual([url]))
    signal('local', scope, change)
    await vi.waitFor(() => expect(asked).toEqual([url, url]))
  })

  it('re-reads only the Space whose decorations changed', async () => {
    follow()
    listSpace('s1')
    listSpace('s2')
    ready('local')
    synced('local', 'space:s1')
    synced('local', 'space:s2')
    await vi.waitFor(() => expect(subtitle('local', 's2')).toHaveLength(1))
    asked.length = 0

    answer = () => snapshot('changed')
    signal('local', 'space:s1', 'decorations.changed')

    await vi.waitFor(() => expect(subtitle('local')).toEqual(['changed']))
    expect(asked).toEqual([DECORATIONS])
  })

  it('reads again after a reconnect, since it may have missed a change', async () => {
    follow()
    listSpace('s1')
    ready('local')
    synced('local', 'spaces')
    synced('local', 'space:s1')
    await vi.waitFor(() => expect(subtitle('local')).toHaveLength(1))

    sockets.drop.get(endpoint('local'))?.()
    expect(asked).toHaveLength(2)
    ready('local')
    synced('local', 'spaces')
    synced('local', 'space:s1')

    await vi.waitFor(() => expect(asked).toHaveLength(4))
    expect(askedFor(CONTRIBUTIONS)).toBe(2)
    expect(askedFor(DECORATIONS)).toBe(2)
  })

  it('keeps two hosts apart', async () => {
    answer = (url) =>
      url.endsWith('contributions')
        ? catalogue(url.startsWith('crowbar:') ? 'remote' : 'near')
        : snapshot(url)

    pairAndList()

    await vi.waitFor(() => expect(subtitle('h1')).toEqual([remote(DECORATIONS)]))
    await vi.waitFor(() => expect(subtitle('local')).toEqual([DECORATIONS]))
    expect(owners('local')).toEqual(['near'])
    expect(owners('h1')).toEqual(['remote'])
  })

  it('keeps what an offline host last said, and drops a host once it is unpaired', async () => {
    pairAndList()
    await vi.waitFor(() => expect(subtitle('h1')).toHaveLength(1))
    await vi.waitFor(() => expect(owners('h1')).toEqual(['git']))

    getOrCreateHostRuntime('h1').getState().setStatus('down')
    sockets.drop.get(endpoint('h1'))?.()
    expect(subtitle('h1')).toHaveLength(1)
    expect(owners('h1')).toEqual(['git'])

    useHostConfigStore.getState().removeHost('h1')
    expect(Object.keys(extensionStore.getState().hosts)).toEqual(['local'])
  })

  it('asks nothing of a host that answers update required', async () => {
    pairRemoteHost('h1')
    getOrCreateHostRuntime('h1').getState().setStatus('update-required')
    follow()
    listSpace('s1', 'h1')
    ready('h1')
    synced('h1', 'spaces')
    synced('h1', 'space:s1')
    ready('local')
    synced('local', 'spaces')

    await vi.waitFor(() => expect(owners('local')).toEqual(['git']))
    expect(asked).toEqual([CONTRIBUTIONS])
    expect(extensionStore.getState().hosts.h1).toBeUndefined()
  })

  it('asks no local daemon of an install that has none', async () => {
    vi.spyOn(hostPorts, 'hasLocalDaemon').mockReturnValue(false)

    pairAndList()

    await vi.waitFor(() => expect(owners('h1')).toEqual(['git']))
    expect(asked.filter((url) => !url.startsWith('crowbar://h1'))).toEqual([])
  })

  it('does not let an older answer overwrite a newer one', async () => {
    const slow = deferred<unknown>()
    follow()
    listSpace('s1')
    ready('local')
    answer = () => slow.promise
    synced('local', 'space:s1')
    answer = () => snapshot('new')
    signal('local', 'space:s1', 'decorations.changed')
    await vi.waitFor(() => expect(subtitle('local')).toEqual(['new']))

    slow.resolve(snapshot('old'))
    answer = () => catalogue('git')
    synced('local', 'spaces')

    await vi.waitFor(() => expect(owners('local')).toEqual(['git']))
    expect(subtitle('local')).toEqual(['new'])
  })

  it('keeps the last decorations when a read fails', async () => {
    follow()
    listSpace('s1')
    ready('local')
    synced('local', 'space:s1')
    await vi.waitFor(() => expect(subtitle('local')).toHaveLength(1))

    answer = () => {
      throw new TypeError('gone')
    }
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.useFakeTimers()
    signal('local', 'space:s1', 'decorations.changed')
    await vi.runAllTimersAsync()
    vi.useRealTimers()

    expect(subtitle('local')).toEqual([DECORATIONS])
    logged.mockRestore()
  })

  it('forgets a Space that is gone, even while its read is on the way', async () => {
    const slow = deferred<unknown>()
    follow()
    listSpace('s1')
    ready('local')
    synced('local', 'space:s1')
    await vi.waitFor(() => expect(subtitle('local')).toHaveLength(1))
    answer = () => slow.promise
    signal('local', 'space:s1', 'decorations.changed')

    forgetEntities('space', ['s1'])
    expect(subtitle('local')).toEqual([])
    slow.resolve(snapshot('late'))
    answer = () => catalogue('git')
    synced('local', 'spaces')

    await vi.waitFor(() => expect(owners('local')).toEqual(['git']))
    expect(subtitle('local')).toEqual([])
  })
})
