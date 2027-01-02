import { describe, expect, it } from 'vitest'
import { rowsLeft } from '@/features/window/space-rows/removal/rows-left'
import { rowFactsOf } from '@/features/window/space-rows/row-facts'
import { spaceTree } from '@/core/entities/sidebar/tree/space-tree'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { removal } from '@/__tests__/__fixtures__/entities/removal'

const own = (id: string, thread: string, over: Partial<Folder> = {}) =>
  folderRecord({ id, owner: 'git', parentId: 'dev', forThread: thread, ...over })

const thread = (id: string, folderId: string, parentThreadId?: string, order = 0) =>
  threadRecord({ thread: id, folderId, parentThreadId, order })

const named = (label: string) => ({ label, titleFrom: 'label' as const })

const folders = [
  own('dev', 'lead', { parentId: undefined, style: named('dev') }),
  own('side', 'aside', { parentId: undefined, order: 1, style: named('side') }),
  own('wt', 'git', { parentThreadId: 'parent' }),
  own('deep', 'deepgit', { parentThreadId: 'plain' }),
  own('far', 'fargit', { parentId: 'side', parentThreadId: 'parent', order: 2 }),
]

const threads = [
  thread('lead', 'dev'),
  thread('aside', 'side'),
  thread('first', 'dev'),
  thread('parent', 'dev', undefined, 1),
  thread('last', 'dev', undefined, 2),
  thread('home', 'side'),
  thread('git', 'wt', 'parent'),
  thread('below', 'wt', 'git'),
  thread('plain', 'dev', 'parent', 1),
  thread('leaf', 'dev', 'plain', 1),
  thread('deepgit', 'deep', 'plain'),
  thread('fargit', 'far', 'parent'),
]

const filedElsewhere = {
  folders: [
    ...folders.map((held) => (held.id === 'far' ? { ...held, parentThreadId: 'below' } : held)),
    own('stacked', 'top', { parentId: 'wt', parentThreadId: 'below', order: 1 }),
  ],
  threads: [...threads, thread('top', 'stacked', 'below')],
}

const filedInDetached = {
  folders: [
    ...folders.map((held) => (held.id === 'far' ? { ...held, parentId: 'gone' } : held)),
    own('gone', '', { parentId: 'side', detached: true, order: 3 }),
  ],
  threads,
}

const userFolder = {
  folders: [folderRecord({ id: 'inner', order: 1 })],
  threads: [
    thread('a', ''),
    thread('x', 'inner', undefined, 5),
    thread('y', 'inner', undefined, 6),
    thread('b', '', undefined, 2),
  ],
}

const byId = <T>(records: readonly T[], id: (record: T) => string) =>
  Object.fromEntries(records.map((data) => [id(data), { v: 1, data }]))

interface World {
  folders: Folder[]
  threads: Thread[]
}

function outline(world: World, operations: ReturnType<typeof removal>[]): string[] {
  const records = {
    spaceId: 's1',
    hostId: 'local',
    folders: byId(world.folders, (held) => held.id),
    threads: byId(world.threads, (held) => held.thread),
    decorations: undefined,
    operations: Object.fromEntries(operations.map((op) => [op.id, op])),
  }
  const tree = spaceTree(world.folders, world.threads, [])
  const factsOf = rowFactsOf(records)
  const left = rowsLeft(tree, new Map(tree.map((row) => [row.id, factsOf(row)])), records)
  const below = (parentId: string | null, depth: number): string[] =>
    left
      .filter((row) => row.parentId === parentId)
      .sort((a, b) => a.order - b.order)
      .flatMap((row) => ['  '.repeat(depth) + row.id, ...below(row.id, depth + 1)])
  return below(null, 0)
}

const git = ['    git', '      below']
const plain = ['    plain', '      deepgit', '      leaf']
const withoutParent = ['lead', '  first', '  git', '    below', '  deepgit', '  last']
const side = ['aside', '  home']
const world = { folders, threads }

describe('rowsLeft', () => {
  it.each([
    [
      'everything while nothing is removed',
      world,
      [],
      ['lead', '  first', '  parent', ...git, ...plain, '    fargit', '  last', ...side],
    ],
    [
      'a removed thread’s worktrees in its place, or back on the branch they were cut from',
      world,
      [removal({ kind: 'thread.remove', threadId: 'parent' })],
      [...withoutParent, ...side, '  fargit'],
    ],
    [
      'a worktree back on its branch past a detached folder',
      filedInDetached,
      [removal({ kind: 'thread.remove', threadId: 'parent' })],
      [...withoutParent, ...side, '  fargit'],
    ],
    [
      'a removed thread’s worktrees on the thread above it',
      world,
      [removal({ kind: 'thread.remove', threadId: 'plain' })],
      ['lead', '  first', '  parent', ...git, '    deepgit', '    fargit', '  last', ...side],
    ],
    [
      'a worktree filed elsewhere when the one above it goes',
      filedElsewhere,
      [removal({ kind: 'row.hold', folderId: 'wt', threadId: 'git' })],
      ['lead', '  first', '  parent', ...plain, '  last', ...side, '  fargit'],
    ],
    [
      'what was inside a removed folder in its place',
      userFolder,
      [removal({ kind: 'folder.remove', folderId: 'inner' })],
      ['a', 'x', 'y', 'b'],
    ],
  ])('leaves %s', (_, held, operations, left) => {
    expect(outline(held, operations)).toEqual(left)
  })
})
