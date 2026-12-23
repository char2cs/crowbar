import { openDB } from 'idb'
import { createStore } from 'zustand'
import type { IDBPDatabase, IDBPTransaction, OpenDBCallbacks, StoreNames } from 'idb'
import type { CrowbarDb } from './crowbar-db'
import { SCHEMA_VERSION, upgradeSchema } from './idb-schema'

interface Connection {
  factory: IDBFactory
  opening: Promise<IDBPDatabase<CrowbarDb>>
}

const connections = createStore<{ held: readonly Connection[] }>()(() => ({ held: [] }))

function forget(factory: IDBFactory, opening?: Promise<IDBPDatabase<CrowbarDb>>): void {
  connections.setState((s) => ({
    held: s.held.filter((c) => c.factory !== factory || (opening && c.opening !== opening)),
  }))
}

export async function getDB(): Promise<IDBPDatabase<CrowbarDb>> {
  const factory = globalThis.indexedDB
  if (!factory) throw new Error('IndexedDB is unavailable')
  const held = connections.getState().held.find((c) => c.factory === factory)
  if (held) return held.opening
  const opening: Promise<IDBPDatabase<CrowbarDb>> = openDatabase(() => forget(factory, opening))
  connections.setState((s) => ({ held: [...s.held, { factory, opening }] }))
  opening.catch(() => forget(factory))
  return opening
}

async function openDatabase(release: () => void): Promise<IDBPDatabase<CrowbarDb>> {
  try {
    return await openDeclared(release)
  } catch (err) {
    if (!(err instanceof DOMException) || err.name !== 'VersionError') throw err
    return openDB<CrowbarDb>('crowbar')
  }
}

function closeWhenBlocking(
  release: () => void,
): NonNullable<OpenDBCallbacks<CrowbarDb>['blocking']> {
  return (_current, _blocked, event) => {
    const held = event.target as IDBDatabase
    held.close()
    release()
  }
}

async function openDeclared(release: () => void): Promise<IDBPDatabase<CrowbarDb>> {
  return openDB<CrowbarDb>('crowbar', SCHEMA_VERSION, {
    blocking: closeWhenBlocking(release),
    terminated: release,
    upgrade: upgradeSchema,
  })
}

export async function commit<Stores extends ArrayLike<StoreNames<CrowbarDb>>>(
  tx: IDBPTransaction<CrowbarDb, Stores, 'readwrite'>,
  write: () => Promise<unknown>,
): Promise<void> {
  await Promise.all([tx.done, (async () => write())()])
}
