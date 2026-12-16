import { openDB } from 'idb'
import type { IDBPDatabase, IDBPTransaction, OpenDBCallbacks, StoreNames } from 'idb'
import type { CrowbarDB } from './crowbar-db'
import { SCHEMA_VERSION, upgradeSchema } from './idb-schema'

const connections = new WeakMap<IDBFactory, Promise<IDBPDatabase<CrowbarDB>>>()

export async function getDB(): Promise<IDBPDatabase<CrowbarDB>> {
  const factory = globalThis.indexedDB
  if (!factory) throw new Error('IndexedDB is unavailable')
  const held = connections.get(factory)
  if (held) return held
  const opening: Promise<IDBPDatabase<CrowbarDB>> = openDatabase(() => {
    if (connections.get(factory) === opening) connections.delete(factory)
  })
  connections.set(factory, opening)
  opening.catch(() => connections.delete(factory))
  return opening
}

async function openDatabase(release: () => void): Promise<IDBPDatabase<CrowbarDB>> {
  try {
    return await openDeclared(release)
  } catch (err) {
    if (!(err instanceof DOMException) || err.name !== 'VersionError') throw err
    return openDB<CrowbarDB>('crowbar')
  }
}

function closeWhenBlocking(
  release: () => void,
): NonNullable<OpenDBCallbacks<CrowbarDB>['blocking']> {
  return (_current, _blocked, event) => {
    const held = event.target as IDBDatabase
    held.close()
    release()
  }
}

async function openDeclared(release: () => void): Promise<IDBPDatabase<CrowbarDB>> {
  return openDB<CrowbarDB>('crowbar', SCHEMA_VERSION, {
    blocking: closeWhenBlocking(release),
    terminated: release,
    upgrade: upgradeSchema,
  })
}

export async function commit<Stores extends ArrayLike<StoreNames<CrowbarDB>>>(
  tx: IDBPTransaction<CrowbarDB, Stores, 'readwrite'>,
  write: () => Promise<unknown>,
): Promise<void> {
  await Promise.all([tx.done, (async () => write())()])
}
