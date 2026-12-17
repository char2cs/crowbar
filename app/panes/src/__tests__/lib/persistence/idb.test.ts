import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { openDB } from 'idb'
import { IDBFactory } from 'fake-indexeddb'
import { commit, getDB } from '@/lib/persistence/idb'
import { SCHEMA_VERSION } from '@/lib/persistence/idb-schema'
import { hydrateCriticalStores } from '@/features/window/lib/boot'
import { holdShownChatFeeds } from '@/features/panes/lib/shown-chat-feeds'
import { retireOrphanedStorage } from '@/lib/persistence/retired-storage'

const ENTITY_STORES = [
  'crowbar_projects',
  'crowbar_repos',
  'crowbar_workspaces',
  'crowbar_folders',
  'crowbar_chats',
] as const

beforeEach(() => {
  vi.stubGlobal('indexedDB', new IDBFactory())
})

afterEach(() => {
  vi.unstubAllGlobals()
})

async function openAhead() {
  const ahead = await openDB('crowbar', 99, {
    upgrade(db) {
      for (const name of ENTITY_STORES) db.createObjectStore(name, { keyPath: 'id' })
    },
  })
  ahead.close()
}

describe('a database newer than this build', () => {
  it('opens it as it is instead of throwing VersionError', async () => {
    await openAhead()
    const db = await getDB()
    expect(db.version).toBe(99)
  })

  it.each(ENTITY_STORES)('keeps the %s store it inherited', async (name) => {
    await openAhead()
    const db = await getDB()
    expect(Array.from(db.objectStoreNames)).toContain(name)
  })

  it('still reads and writes through the cache it inherited', async () => {
    await openAhead()
    const db = await getDB()
    await db.put('crowbar_folders', {
      id: 'f1',
      repoId: 'r1',
      projectId: 'p1',
      name: 'spikes',
      order: 0,
    })
    expect(await db.get('crowbar_folders', 'f1')).toMatchObject({ name: 'spikes' })
  })
})

describe('a database already at this build’s version', () => {
  it('boots on it without changing its version or its stores', async () => {
    const earlier = await getDB()
    await earlier.put('crowbar_chats', { id: 'c1', title: 'kept' } as never)
    const stores = Array.from(earlier.objectStoreNames).sort()
    localStorage.setItem('crowbar:cache-version', '2')

    await hydrateCriticalStores()
    await Promise.all([holdShownChatFeeds(), retireOrphanedStorage()])

    const after = await openDB('crowbar')
    expect(after.version).toBe(SCHEMA_VERSION)
    expect(Array.from(after.objectStoreNames).sort()).toEqual(stores)
    expect(await after.get('crowbar_chats', 'c1')).toEqual({ id: 'c1', title: 'kept' })
    after.close()
    expect(localStorage.getItem('crowbar:cache-version')).toBe('2')
  })
})

describe('concurrent callers', () => {
  it('share ONE open, so a version change cannot deadlock against itself', async () => {
    const older = await openDB('crowbar', 9, {
      upgrade(db) {
        for (const name of ENTITY_STORES) db.createObjectStore(name, { keyPath: 'id' })
      },
    })
    older.close()

    const [a, b, c] = await Promise.all([getDB(), getDB(), getDB()])
    expect(a).toBe(b)
    expect(b).toBe(c)
    expect(a.version).toBe(SCHEMA_VERSION)
  })
})

describe('another window upgrading', () => {
  it('is not held by this connection, and the next call opens at the new version', async () => {
    const held = await getDB()
    const upgraded = await openDB('crowbar', 99)
    upgraded.close()

    const reopened = await getDB()
    expect(reopened).not.toBe(held)
    expect(reopened.version).toBe(99)
  })
})

describe('the connection', () => {
  it('fails with a plain message when the browser has no IndexedDB', async () => {
    vi.stubGlobal('indexedDB', undefined)
    await expect(getDB()).rejects.toThrow('IndexedDB is unavailable')
  })
})

describe('commit', () => {
  it('resolves once the write and its transaction are done', async () => {
    const db = await getDB()
    const tx = db.transaction('crowbar_chats', 'readwrite')
    await commit(tx, () => tx.store.put({ id: 'c1', title: 'kept' } as never))
    expect(await db.get('crowbar_chats', 'c1')).toEqual({ id: 'c1', title: 'kept' })
  })

  it('rejects with the failure of the write', async () => {
    const db = await getDB()
    const tx = db.transaction('crowbar_chats', 'readwrite')
    const failing = () => Promise.reject(new Error('write refused'))
    await expect(commit(tx, failing)).rejects.toThrow('write refused')
  })
})
