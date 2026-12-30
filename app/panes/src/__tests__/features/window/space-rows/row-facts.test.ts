import { describe, expect, it } from 'vitest'
import { rowFactsOf } from '@/features/window/space-rows/row-facts'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'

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
    decorations: undefined,
  })(tree(rowId))

describe('rowFactsOf', () => {
  it.each([
    ['the folder itself', 'w', [gitFolder()], 'w'],
    ['the thread a folder is drawn as', 't', [gitFolder({ forThread: 't' })], 'w'],
    ['a detached folder’s thread', 't', [gitFolder({ forThread: 't', detached: true })], undefined],
    ['a folder of another Space', 't', [gitFolder({ forThread: 't', spaceId: 's2' })], undefined],
    ['a row with no record yet', 'ghost', [], undefined],
  ])('finds the folder of %s', (_, rowId, folders, id) => {
    expect(factsOf(rowId, folders).folder?.id).toBe(id)
  })
})
