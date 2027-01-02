import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IDBFactory } from 'fake-indexeddb'
import { recalledThread } from '@/lib/host/thread-recall'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { pairRemoteHost } from '@/__tests__/__fixtures__/entities/remote-host'
import { getDB } from '@/lib/persistence/idb/idb'
import { abortDuring, watchUnhandled } from '@/__tests__/__fixtures__/aborted-write'
import {
  hydrateHostPlacements,
  persistedHostOf,
  startHostPlacementCache,
} from '@/features/hosts/lib/placement/host-placements'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  chatEntity,
  markProjectsSynced,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

let stop: () => void

beforeEach(async () => {
  vi.stubGlobal('indexedDB', new IDBFactory())
  resetEntities()
  await hydrateHostPlacements()
  stop = startHostPlacementCache()
})
afterEach(() => stop())

const stored = async () => (await (await getDB()).getAll('host-placements')).length
async function restart() {
  stop()
  resetEntities()
  await hydrateHostPlacements()
  stop = startHostPlacementCache()
}

describe('host placements', () => {
  it('survives a restart: a listed thread and chat name their host', async () => {
    putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-1')
    putEntities('chat', [chatEntity({ id: 'c1', workspaceId: 'w1' })], 'local')
    await vi.waitFor(async () => expect(await stored()).toBe(2))

    await restart()

    expect(persistedHostOf('thread', 'w1')).toBe('host-1')
    expect(persistedHostOf('thread', 'c1')).toBe('local')
    expect(persistedHostOf('thread', 'nope')).toBeNull()
  })

  it('survives a restart with the space a thread is in, so it can be written to at once', async () => {
    putEntities('thread', [threadRecord({ thread: 'w1', spaceId: 's7' })], 'host-1')
    await vi.waitFor(async () => expect(await stored()).toBe(1))

    await restart()

    expect(recalledThread('w1')).toEqual({ hostId: 'host-1', spaceId: 's7' })
    expect(recalledThread('nope')).toBeNull()
  })

  it('names no host for an id two hosts both held', async () => {
    putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-1')
    putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-2')
    await vi.waitFor(async () => expect(await stored()).toBe(2))

    await restart()

    expect(persistedHostOf('thread', 'w1')).toBeNull()
  })

  it('drops a row the daemon removes', async () => {
    putEntities('thread', [threadRecord({ thread: 'c1' })], 'host-1')
    await vi.waitFor(async () => expect(await stored()).toBe(1))

    const { entityStore } = await import('@/core/entities/entity/entity-store')
    entityStore.setState((s) => ({ byKind: { ...s.byKind, thread: {} } }))

    await vi.waitFor(async () => expect(await stored()).toBe(0))
  })

  it('replaces what a host once held when its list lands without it', async () => {
    putEntities(
      'thread',
      [threadRecord({ thread: 'w1' }), threadRecord({ thread: 'w2' })],
      'host-1',
    )
    await vi.waitFor(async () => expect(await stored()).toBe(2))
    await restart()
    expect(persistedHostOf('thread', 'w2')).toBe('host-1')

    putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-1')
    markProjectsSynced('host-1')

    await vi.waitFor(() => expect(persistedHostOf('thread', 'w2')).toBeNull())
    expect(persistedHostOf('thread', 'w1')).toBe('host-1')
    await vi.waitFor(async () => expect(await stored()).toBe(1))
  })

  it('forgets a removed host with its rows only', async () => {
    putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-1')
    putEntities('thread', [threadRecord({ thread: 'w2' })], 'host-2')
    await vi.waitFor(async () => expect(await stored()).toBe(2))
    pairRemoteHost('host-1')
    await restart()

    useHostConfigStore.getState().removeHost('host-1')
    await vi.waitFor(async () => expect(await stored()).toBe(1))

    expect(persistedHostOf('thread', 'w1')).toBeNull()
    expect(persistedHostOf('thread', 'w2')).toBe('host-2')
    expect(await stored()).toBe(1)
  })

  it.each([
    {
      write: 'a placement write',
      method: 'put' as const,
      before: async () => {},
      act: () => putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-1'),
    },
    {
      write: "forgetting a removed host's placements",
      method: 'delete' as const,
      before: async () => {
        putEntities('thread', [threadRecord({ thread: 'w1' })], 'host-1')
        await vi.waitFor(async () => expect(await stored()).toBe(1))
        pairRemoteHost('host-1')
      },
      act: () => useHostConfigStore.getState().removeHost('host-1'),
    },
  ])(
    'leaves no unhandled rejection when the database aborts $write',
    async ({ method, before, act }) => {
      await before()
      const watch = watchUnhandled()
      try {
        const aborted = abortDuring(method)
        act()
        await vi.waitFor(() => expect(aborted).toHaveBeenCalled())
        await watch.flush()
        expect(watch.seen).toEqual([])
      } finally {
        watch.stop()
      }
    },
  )

  it('reads as empty when IndexedDB is unavailable', async () => {
    vi.stubGlobal('indexedDB', undefined)

    await expect(hydrateHostPlacements()).resolves.toBeUndefined()

    expect(persistedHostOf('thread', 'w1')).toBeNull()
  })
})
