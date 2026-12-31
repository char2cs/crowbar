import type { IDBPDatabase } from 'idb'
import type { CrowbarDb } from './crowbar-db'

export const SCHEMA_VERSION = 18

const EDITOR_STATE = 'editor-state'
const QUERY_CACHE = 'query-cache'
const WORKSPACE_LAYOUT = 'workspace-layout'
const WORKSPACE_ID = 'workspaceId'
const CHAT_ID = 'chatId'
const HOST_ID = 'hostId'
const BY_KEY = { keyPath: 'key' }
const BY_ID = { keyPath: 'id' }

const RETIRED_V10 = ['ui-preferences', 'workspace-hierarchy']
const RETIRED_V12 = [
  'git-data',
  'file-tree-data',
  'branch-review-data',
  'chats-data',
  'crowbar_threads',
]
const KEYED_CACHES_V5 = [
  'workspaces-data',
  'git-data',
  'file-tree-data',
  'branch-review-data',
  'chat-history',
  'projects-data',
]
const ENTITY_MIRRORS_V7 = [
  'crowbar_projects',
  'crowbar_repos',
  'crowbar_workspaces',
  'crowbar_threads',
]

type Schema = IDBPDatabase<CrowbarDb>

function rawOf(db: Schema): IDBDatabase {
  return db as unknown as IDBDatabase
}

function dropStoreIfPresent(db: Schema, name: string): void {
  const raw = rawOf(db)
  if (raw.objectStoreNames.contains(name)) raw.deleteObjectStore(name)
}

function createBaseStores(db: Schema): void {
  const raw = rawOf(db)
  db.createObjectStore(WORKSPACE_LAYOUT, { keyPath: WORKSPACE_ID })
  raw
    .createObjectStore(EDITOR_STATE, { keyPath: [WORKSPACE_ID, 'bufferId'] })
    .createIndex(WORKSPACE_ID, WORKSPACE_ID)
  raw.createObjectStore('ui-preferences')
  raw.createObjectStore(QUERY_CACHE)
}

function recreateWorkspaceLayout(db: Schema): void {
  db.deleteObjectStore(WORKSPACE_LAYOUT)
  db.createObjectStore(WORKSPACE_LAYOUT, { keyPath: WORKSPACE_ID })
}

function addSidebarAndHierarchy(db: Schema): void {
  db.createObjectStore('sidebar-ui')
  rawOf(db).createObjectStore('workspace-hierarchy', { keyPath: 'repoId' })
}

function addLegacyReviewStore(db: Schema): void {
  rawOf(db).createObjectStore('branch-review', { keyPath: 'wsId' })
}

function addKeyedCaches(db: Schema): void {
  dropStoreIfPresent(db, QUERY_CACHE)
  for (const name of KEYED_CACHES_V5) rawOf(db).createObjectStore(name, BY_KEY)
}

function addChatsData(db: Schema): void {
  rawOf(db).createObjectStore('chats-data', BY_KEY)
}

function addEntityMirrors(db: Schema): void {
  for (const name of ENTITY_MIRRORS_V7) rawOf(db).createObjectStore(name, BY_ID)
}

function addFolders(db: Schema): void {
  db.createObjectStore('crowbar_folders', BY_ID)
}

function addChats(db: Schema): void {
  db.createObjectStore('crowbar_chats', BY_ID)
}

function dropRetiredV10(db: Schema): void {
  for (const name of RETIRED_V10) dropStoreIfPresent(db, name)
}

function dropRetiredV12(db: Schema): void {
  for (const name of RETIRED_V12) dropStoreIfPresent(db, name)
}

function dropLegacyReviewStore(db: Schema): void {
  dropStoreIfPresent(db, 'branch-review')
}

function swapEditorStateForDrafts(db: Schema): void {
  dropStoreIfPresent(db, EDITOR_STATE)
  if (rawOf(db).objectStoreNames.contains('editor-drafts')) return
  db.createObjectStore('editor-drafts', { keyPath: 'uri' })
}

function addChatFeeds(db: Schema): void {
  const feeds = db.createObjectStore('chat-feeds', { keyPath: [HOST_ID, CHAT_ID] })
  feeds.createIndex('savedAt', 'savedAt')
  feeds.createIndex(CHAT_ID, CHAT_ID)
}

function addHostPlacements(db: Schema): void {
  db.createObjectStore('host-placements', BY_KEY).createIndex(HOST_ID, HOST_ID)
}

function addDraftFiles(db: Schema): void {
  db.createObjectStore('draft-files')
}

interface Migration {
  version: number
  apply: (db: Schema) => void
}

const MIGRATIONS: readonly Migration[] = [
  { version: 1, apply: createBaseStores },
  { version: 2, apply: recreateWorkspaceLayout },
  { version: 3, apply: addSidebarAndHierarchy },
  { version: 4, apply: addLegacyReviewStore },
  { version: 5, apply: addKeyedCaches },
  { version: 6, apply: addChatsData },
  { version: 7, apply: addEntityMirrors },
  { version: 8, apply: addFolders },
  { version: 9, apply: addChats },
  { version: 10, apply: dropRetiredV10 },
  { version: 12, apply: dropRetiredV12 },
  { version: 14, apply: swapEditorStateForDrafts },
  { version: 15, apply: addChatFeeds },
  { version: 16, apply: addHostPlacements },
  { version: 17, apply: dropLegacyReviewStore },
  { version: 18, apply: addDraftFiles },
]

export function upgradeSchema(db: Schema, oldVersion: number): void {
  for (const migration of MIGRATIONS) if (oldVersion < migration.version) migration.apply(db)
}
