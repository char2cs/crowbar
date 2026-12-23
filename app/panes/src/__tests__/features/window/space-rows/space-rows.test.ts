import { describe, expect, it } from 'vitest'
import { spaceRows, type SpaceRowsInput } from '@/features/window/space-rows/space-rows'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import type { Operation } from '@/core/entities/operation/operation'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const tree = (id: string, over: Partial<TreeRow> = {}): TreeRow => ({
  id,
  kind: 'chat',
  rank: 2,
  parentId: null,
  order: 0,
  label: id,
  working: false,
  ...over,
})

const folderRow = (id: string, over: Partial<TreeRow> = {}) =>
  tree(id, { kind: 'folder', rank: 0, ...over })

const stored = <T>(records: T[], id: (record: T) => string) =>
  Object.fromEntries(records.map((data) => [id(data), { v: 1, data }]))

const folders = (...records: Folder[]) => stored(records, (folder) => folder.id)
const threads = (...records: Thread[]) => stored(records, (thread) => thread.thread)

const worktree = (over: Partial<Folder> = {}) =>
  folderRecord({
    id: 'w',
    owner: 'git',
    path: '/w/feature',
    forThread: 't',
    style: { label: 'feature', font: 'mono' },
    ...over,
  })

const input = (over: Partial<SpaceRowsInput>): SpaceRowsInput => ({
  spaceId: 's1',
  hostId: 'local',
  tree: [],
  folders: {},
  threads: {},
  decorations: undefined,
  operations: {},
  ...over,
})

const subtitle = (text: string) => ({
  owner: 'git',
  surface: 'row.subtitle',
  kind: 'subtitle' as const,
  data: {
    segments: [
      { text, tone: 'muted', mono: true },
      { text: '+3', tone: 'positive', mono: true },
      { text: 'x', tone: 'loud', mono: true },
    ],
    priority: 0,
  },
})

const lock = {
  owner: 'git',
  surface: 'row.badges',
  kind: 'badge' as const,
  data: { icon: 'lock-fill', tone: 'neutral', lead: true, compact: false },
}

const rowsOf = (over: Partial<SpaceRowsInput>) => spaceRows(input(over)).rows

const removal = (over: Partial<Operation> & { kind: string }): Operation => ({
  id: 'op',
  label: '',
  spaceId: 's1',
  state: 'accepted',
  items: [],
  dismissed: false,
  createdAt: '',
  updatedAt: '',
  local: true,
  ...over,
})

describe('spaceRows', () => {
  const owned = {
    tree: [tree('t', { label: 'Fix it' })],
    folders: folders(worktree()),
    threads: threads(threadRecord({ thread: 't' })),
  }

  it('gives a worktree row the subtitle and lock of its folder', () => {
    const [row] = rowsOf({
      ...owned,
      decorations: { folder: { w: [subtitle('feature'), lock] } },
    })

    expect(row!.subtitle).toEqual([
      { text: 'feature', tone: 'muted', mono: true },
      { text: '+3', tone: 'positive', mono: true },
    ])
    expect(row!.badges).toEqual([{ icon: 'lock-fill', tone: 'neutral', lead: true }])
  })

  it('reads the thread’s decorations too for a folder drawn as its thread', () => {
    const [row] = rowsOf({ ...owned, decorations: { thread: { t: [subtitle('thread')] } } })
    expect(row!.subtitle?.[0]?.text).toBe('thread')
  })

  it('leaves a row nothing was said about plain', () => {
    const [row] = rowsOf(owned)
    expect(row).not.toHaveProperty('subtitle')
    expect(row).not.toHaveProperty('badges')
    expect(row).not.toHaveProperty('mark')
  })

  it.each([
    ['lock-fill', { kind: 'icon', value: 'lock-fill' }],
    ['🚀', { kind: 'emoji', value: '🚀' }],
    ['image:abc', { kind: 'image', value: '/v1/spaces/s1/folders/w/icon?v=abc' }],
  ])('draws the folder’s style icon %s', (icon, mark) => {
    const folder = folderRecord({ id: 'w', style: { icon } })
    const [row] = rowsOf({ tree: [folderRow('w')], folders: folders(folder) })
    expect(row!.mark).toEqual(mark)
  })

  const nested = {
    tree: [
      folderRow('f'),
      folderRow('inner', { parentId: 'f' }),
      tree('a', { parentId: 'inner' }),
      tree('b', { parentId: 'a' }),
    ],
    folders: folders(folderRecord({ id: 'f' }), folderRecord({ id: 'inner', parentId: 'f' })),
    threads: threads(
      threadRecord({ thread: 'a', folderId: 'inner' }),
      threadRecord({ thread: 'b', parentThreadId: 'a' }),
    ),
  }
  const shape = (operation: Operation, over: Partial<SpaceRowsInput> = nested) =>
    rowsOf({ ...over, operations: { op: operation } }).map((r) => [r.id, r.parentId])

  it('hides a removed thread with what is under it', () => {
    expect(shape(removal({ kind: 'thread.remove', threadId: 'a' }))).toEqual([
      ['f', null],
      ['inner', 'f'],
    ])
  })

  it('moves what is inside a removed folder up a level', () => {
    expect(shape(removal({ kind: 'folder.remove', folderId: 'inner' }))).toEqual([
      ['f', null],
      ['a', 'f'],
      ['b', 'a'],
    ])
  })

  it('stops hiding a held row once its folder is gone', () => {
    const operation = removal({ kind: 'row.hold', folderId: 'w', threadId: 't' })
    expect(shape(operation, owned)).toEqual([])
    expect(shape(operation, { ...owned, folders: {} })).toEqual([['t', null]])
  })
})
