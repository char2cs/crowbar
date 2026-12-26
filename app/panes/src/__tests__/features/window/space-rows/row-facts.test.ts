import { describe, expect, it } from 'vitest'
import { rowFactsOf } from '@/features/window/space-rows/row-facts'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const tree = (id: string): TreeRow => ({
  id,
  kind: 'chat',
  rank: 2,
  parentId: null,
  order: 0,
  label: id,
  working: false,
})

const stored = <T>(records: T[], id: (record: T) => string) =>
  Object.fromEntries(records.map((data) => [id(data), { v: 1, data }]))

const gitFolder = (over: Partial<Folder> = {}) =>
  folderRecord({ id: 'w', owner: 'git', enabled: false, ...over })

const factsOf = (rowId: string, folders: Folder[]) =>
  rowFactsOf({
    spaceId: 's1',
    hostId: 'local',
    folders: stored(folders, (folder) => folder.id),
    threads: stored([threadRecord({ thread: 't', folderId: 'inner' })], (t) => t.thread),
    decorations: undefined,
  })(tree(rowId))

describe('rowFactsOf', () => {
  const inner = folderRecord({ id: 'inner', parentId: 'w' })

  it.each([
    ['a thread inside a switched-off folder', 't', [gitFolder(), inner], null, true],
    ['that folder itself', 'w', [gitFolder()], 'git', true],
    ['an enabled extension’s folder', 'w', [gitFolder({ enabled: true })], 'git', false],
    ['the thread a folder is drawn as', 't', [gitFolder({ forThread: 't' })], 'git', true],
    [
      'a detached folder’s thread',
      't',
      [gitFolder({ forThread: 't', detached: true })],
      null,
      false,
    ],
  ])('tells the owner of %s', (_, rowId, folders, owner, ownerOff) => {
    expect(factsOf(rowId, folders)).toMatchObject({ owner, ownerOff })
  })

  it.each([
    ['a row with no record yet', 'ghost', [], false],
    ['a busy folder', 'w', [folderRecord({ id: 'w', state: { kind: 'busy' } })], false],
    ['a stored thread', 't', [], true],
  ])('says whether %s can be acted on', (_, rowId, folders, ready) => {
    expect(factsOf(rowId, folders).ready).toBe(ready)
  })
})
