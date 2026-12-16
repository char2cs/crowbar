import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { openDB, type IDBPDatabase } from 'idb'
import { IDBFactory } from 'fake-indexeddb'
import { getDB } from '@/lib/persistence/idb'
import { SCHEMA_VERSION } from '@/lib/persistence/idb-schema'
import {
  loadBranchReviewViewed,
  saveBranchReviewViewed,
} from '@/lib/persistence/branch-review-viewed'

beforeEach(() => {
  vi.stubGlobal('indexedDB', new IDBFactory())
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const RETIRED_V12 = [
  'git-data',
  'file-tree-data',
  'branch-review-data',
  'chats-data',
  'crowbar_threads',
]
const RETIRED_V10 = ['ui-preferences', 'workspace-hierarchy']
const RETIRED = [...RETIRED_V10, ...RETIRED_V12]
const KEYED_STORES = ['projects-data', 'chat-history', 'crowbar_chats']

type StoreSeed = [string, IDBObjectStoreParameters | undefined, unknown, IDBValidKey?]

const byKey = (keyPath: string): IDBObjectStoreParameters => ({ keyPath })

const V9_STORES: StoreSeed[] = [
  ['workspace-layout', byKey('workspaceId'), { workspaceId: 'window', panes: {} }],
  ['editor-state', byKey('bufferId'), null],
  ['ui-preferences', undefined, { theme: 'dark' }, 'global'],
  ['sidebar-ui', undefined, { collapsedChatRows: ['c1'] }, 'global'],
  ['workspace-hierarchy', byKey('repoId'), { repoId: 'r1', entries: [] }],
  ['branch-review', byKey('wsId'), { wsId: 'ws1', viewed: {} }],
  ['workspaces-data', byKey('key'), { key: 'k', data: 1, fetchedAt: 1 }],
  ['git-data', byKey('key'), { key: 'k', data: 2, fetchedAt: 1 }],
  ['file-tree-data', byKey('key'), { key: 'k', data: 3, fetchedAt: 1 }],
  ['branch-review-data', byKey('key'), { key: 'k', data: 4, fetchedAt: 1 }],
  ['chat-history', byKey('key'), { key: 'k', data: 5, fetchedAt: 1 }],
  ['projects-data', byKey('key'), { key: 'k', data: 6, fetchedAt: 1 }],
  ['chats-data', byKey('key'), { key: 'k', data: 7, fetchedAt: 1 }],
  ['crowbar_projects', byKey('id'), { id: 'p1' }],
  ['crowbar_repos', byKey('id'), { id: 'r1' }],
  ['crowbar_workspaces', byKey('id'), { id: 'w1' }],
  ['crowbar_threads', byKey('id'), { id: 't1' }],
  ['crowbar_folders', byKey('id'), { id: 'f1' }],
  ['crowbar_chats', byKey('id'), { id: 'c1', workspaceId: 'w1' }],
]

const EDITOR_STATE_ROW = { workspaceId: 'w1', bufferId: 'b1', cursorLine: 3 }

function storeNames(db: { objectStoreNames: DOMStringList }): string[] {
  return Array.from(db.objectStoreNames)
}

function keyOf(value: unknown, params: IDBObjectStoreParameters | undefined): IDBValidKey {
  const keyPath = params?.keyPath as string
  return (value as Record<string, IDBValidKey>)[keyPath]
}

function createV9Store(db: IDBPDatabase, [name, params]: StoreSeed): void {
  if (name !== 'editor-state') {
    db.createObjectStore(name, params)
    return
  }
  db.createObjectStore(name, { keyPath: ['workspaceId', 'bufferId'] }).createIndex(
    'workspaceId',
    'workspaceId',
  )
}

function createV9Stores(db: IDBPDatabase): void {
  V9_STORES.forEach((seed) => createV9Store(db, seed))
}

async function seedV9(): Promise<void> {
  const v9 = await openDB('crowbar', 9, { upgrade: createV9Stores })
  for (const [name, , value, key] of V9_STORES) {
    await v9.put(name, name === 'editor-state' ? EDITOR_STATE_ROW : value, key)
  }
  v9.close()
}

function createKeyedStores(db: IDBPDatabase, names: string[]): void {
  for (const name of names) {
    db.createObjectStore(name, { keyPath: name.startsWith('crowbar_') ? 'id' : 'key' })
  }
}

async function seedStoresAt(version: number, names: string[]): Promise<IDBPDatabase> {
  return openDB('crowbar', version, { upgrade: (db) => createKeyedStores(db, names) })
}

function createV13Stores(db: IDBPDatabase): void {
  db.createObjectStore('editor-state', { keyPath: ['workspaceId', 'bufferId'] })
  db.createObjectStore('projects-data', { keyPath: 'key' })
}

async function survivingRow(
  db: IDBPDatabase,
  [name, params, value, key]: StoreSeed,
): Promise<unknown> {
  return db.get(name, key ?? keyOf(value, params))
}

describe('a fresh database', () => {
  it.each([
    'workspaces-data',
    'chat-history',
    'projects-data',
    'crowbar_projects',
    'crowbar_repos',
  ])('has the %s store', async (name) => {
    expect(storeNames(await getDB())).toContain(name)
  })

  it.each(['query-cache', 'editor-state', ...RETIRED])('has no %s store', async (name) => {
    expect(storeNames(await getDB())).not.toContain(name)
  })

  it('round-trips a record through workspaces-data', async () => {
    const db = await getDB()
    await db.put('workspaces-data', { key: '/repo', data: { n: 1 }, fetchedAt: 42 })
    expect((await db.get('workspaces-data', '/repo'))?.fetchedAt).toBe(42)
  })

  it.each([
    ['crowbar_folders', { id: 'f1', name: 'spikes' }],
    ['crowbar_workspaces', { id: 'w1', branch: 'main' }],
  ] as const)('stores %s rows keyed by id', async (name, row) => {
    const db = await getDB()
    await db.put(name, row as never)
    expect(await db.get(name, row.id)).toEqual(row)
  })

  it('keeps unsaved editor text as drafts keyed by document uri', async () => {
    const db = await getDB()
    const draft = { uri: 'crowbar://w/ws1/a.ts', text: 'mine', savedText: 'disk', updatedAt: 1 }
    await db.put('editor-drafts', draft)
    expect(await db.get('editor-drafts', draft.uri)).toEqual(draft)
  })
})

describe('upgrading an older database', () => {
  it('drops the retired stores from a v9 database and keeps everything else', async () => {
    const v9 = await seedStoresAt(9, [...RETIRED_V12, 'sidebar-ui'])
    v9.close()
    const db = await getDB()
    expect(db.version).toBe(SCHEMA_VERSION)
    for (const name of RETIRED_V12) expect(storeNames(db)).not.toContain(name)
    expect(storeNames(db)).toContain('sidebar-ui')
  })

  it('keeps the data of every surviving store of a base-build v9 database', async () => {
    await seedV9()
    const db = await getDB()
    const dropped = [...RETIRED, 'editor-state']
    for (const seed of V9_STORES.filter(([name]) => !dropped.includes(name))) {
      expect(await survivingRow(db as unknown as IDBPDatabase, seed), seed[0]).toEqual(seed[2])
    }
    for (const name of dropped) expect(storeNames(db)).not.toContain(name)
  })

  it('gives a database a v13 build left the drafts store, and drops its editor-state', async () => {
    const v13 = await openDB('crowbar', 13, { upgrade: createV13Stores })
    await v13.put('projects-data', { key: 'k', data: 2, fetchedAt: 1 })
    v13.close()
    const db = await getDB()
    expect(db.version).toBe(SCHEMA_VERSION)
    expect(storeNames(db)).not.toContain('editor-state')
    await db.put('editor-drafts', { uri: 'u', text: 't', savedText: 's', updatedAt: 1 })
    expect((await db.get('projects-data', 'k'))?.data).toBe(2)
  })

  it('drops the retired stores from a v11 database and keeps the stores still in use', async () => {
    const v11 = await seedStoresAt(11, [...RETIRED_V12, ...KEYED_STORES])
    await v11.put('git-data', { key: 'k', data: 1, fetchedAt: 1 })
    await v11.put('projects-data', { key: 'k', data: 2, fetchedAt: 1 })
    await v11.put('crowbar_chats', { id: 'c1' })
    v11.close()
    const db = await getDB()
    for (const name of RETIRED_V12) expect(storeNames(db)).not.toContain(name)
    expect((await db.get('projects-data', 'k'))?.data).toBe(2)
    expect(await db.get('crowbar_chats', 'c1')).toEqual({ id: 'c1' })
  })
})

describe('branch-review viewed state', () => {
  it('round-trips a workspace viewed map and keeps workspaces apart', async () => {
    await saveBranchReviewViewed('ws1', { 'a.ts': 'M|3|1' })
    await saveBranchReviewViewed('ws2', {})
    expect(await loadBranchReviewViewed('ws1')).toEqual({ 'a.ts': 'M|3|1' })
    expect(await loadBranchReviewViewed('ws2')).toEqual({})
    expect(await loadBranchReviewViewed('ws3')).toBeNull()
  })

  it('treats a row from before the reshape as having nothing viewed', async () => {
    const db = await getDB()
    await (db as unknown as IDBPDatabase).put('branch-review', {
      wsId: 'ws1',
      description: 'old',
      threads: [],
    })
    expect(await loadBranchReviewViewed('ws1')).toBeNull()
  })
})
