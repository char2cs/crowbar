import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { openDB, type IDBPDatabase } from 'idb'
import { IDBFactory } from 'fake-indexeddb'
import { retireOrphanedStorage } from '@/lib/persistence/retired-storage'

const RETIRED_SETTINGS = {
  'crowbar:settings:editorEngine': '"monaco"',
  'crowbar:settings:formatter': '"prettier"',
  'crowbar:settings:lintOnSave': 'false',
  'crowbar:settings:externalEditor': '"none"',
  'crowbar:settings:customEditorCommand': '""',
  'debug-scroll': 'true',
  'crowbar:settings:showBuildReadout': 'true',
}

function createParsersStore(db: IDBPDatabase) {
  db.createObjectStore('parsers', { keyPath: 'languageId' })
}

function createKeptStore(db: IDBPDatabase) {
  db.createObjectStore('kept')
}

describe('retireOrphanedStorage', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.stubGlobal('indexedDB', new IDBFactory())
  })

  afterEach(() => vi.unstubAllGlobals())

  it.each(Object.entries(RETIRED_SETTINGS))(
    'removes the retired localStorage key %s',
    async (key, value) => {
      localStorage.setItem(key, value)
      localStorage.setItem('crowbar:settings:fontFamily', '"Geist Mono Variable"')

      await retireOrphanedStorage()

      expect(localStorage.getItem(key)).toBeNull()
      expect(localStorage.getItem('crowbar:settings:fontFamily')).toBe('"Geist Mono Variable"')
    },
  )

  it('deletes the retired tree-sitter parser cache database, and only it', async () => {
    const parsers = await openDB('crowbar-parser-cache', 1, { upgrade: createParsersStore })
    await parsers.put('parsers', { languageId: 'typescript', size: 1 })
    parsers.close()
    ;(await openDB('crowbar', 1, { upgrade: createKeptStore })).close()

    await retireOrphanedStorage()

    const names = (await indexedDB.databases()).map((d) => d.name)
    expect(names).not.toContain('crowbar-parser-cache')
    expect(names).toContain('crowbar')
  })

  it('is a no-op on a fresh profile', async () => {
    await expect(retireOrphanedStorage()).resolves.toBeUndefined()
    expect(await indexedDB.databases()).toEqual([])
  })
})
