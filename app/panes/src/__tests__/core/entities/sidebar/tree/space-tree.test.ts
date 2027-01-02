import { describe, expect, it } from 'vitest'
import { pendingThreads } from '@/core/entities/sidebar/tree/pending-thread'
import { spaceTree } from '@/core/entities/sidebar/tree/space-tree'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import type { Operation } from '@/core/entities/operation/operation'

const outline = (rows: ReturnType<typeof spaceTree>) =>
  rows.map((r) => `${r.kind}:${r.id}<${r.parentId ?? ''}`)

const create = (over: Partial<Operation> = {}): Operation => ({
  id: 'new',
  kind: 'thread.create',
  label: 'New thread',
  spaceId: 's1',
  threadId: 'new',
  state: 'running',
  items: [],
  dismissed: false,
  createdAt: '2026-12-22T12:00:00Z',
  updatedAt: '2026-12-22T12:00:00Z',
  ...over,
})

describe('the tree of a Space', () => {
  it.each([
    [
      'files a thread under its parent thread, else its folder, a folder under its parent',
      [folderRecord({ id: 'f' }), folderRecord({ id: 'g', parentId: 'f' })],
      [
        threadRecord({ thread: 't', folderId: 'g' }),
        threadRecord({ thread: 'u', folderId: 'f', parentThreadId: 't' }),
        threadRecord({ thread: 'w', folderId: 'f', parentThreadId: 'gone' }),
      ],
      ['chat:t<g', 'chat:u<t', 'chat:w<f', 'folder:f<', 'folder:g<f'],
    ],
    [
      'puts a missing parent and every member of a cycle at the root',
      [folderRecord({ id: 'x', parentId: 'y' }), folderRecord({ id: 'y', parentId: 'x' })],
      [threadRecord({ thread: 't', folderId: 'nowhere' })],
      ['chat:t<', 'folder:x<', 'folder:y<'],
    ],
    [
      'files a git thread below its parent thread, with its own threads below it',
      [
        folderRecord({ id: 'dev' }),
        folderRecord({ id: 'wt', parentId: 'dev', parentThreadId: 'p', forThread: 'k' }),
      ],
      [
        threadRecord({ thread: 'p', folderId: 'dev' }),
        threadRecord({ thread: 'k', folderId: 'wt', parentThreadId: 'p' }),
        threadRecord({ thread: 'n', folderId: 'wt', parentThreadId: 'k' }),
      ],
      ['chat:k<p', 'chat:n<k', 'chat:p<dev', 'folder:dev<'],
    ],
    [
      'files a git thread that holds its own parent in its folder',
      [
        folderRecord({ id: 'dev' }),
        folderRecord({ id: 'wt', parentId: 'dev', parentThreadId: 'p', forThread: 'k' }),
      ],
      [
        threadRecord({ thread: 'p', folderId: 'wt' }),
        threadRecord({ thread: 'k', folderId: 'wt', parentThreadId: 'p' }),
        threadRecord({ thread: 'n', folderId: 'wt', parentThreadId: 'p' }),
      ],
      ['chat:k<dev', 'chat:n<p', 'chat:p<k', 'folder:dev<'],
    ],
    [
      'files two git threads under each other in their folders',
      [
        folderRecord({ id: 'dev' }),
        folderRecord({ id: 'one', parentId: 'dev', parentThreadId: 'b', forThread: 'a' }),
        folderRecord({ id: 'two', parentId: 'dev', parentThreadId: 'a', forThread: 'b' }),
      ],
      [
        threadRecord({ thread: 'a', folderId: 'one', parentThreadId: 'b' }),
        threadRecord({ thread: 'b', folderId: 'two', parentThreadId: 'a' }),
      ],
      ['chat:a<dev', 'chat:b<dev', 'folder:dev<'],
    ],
    [
      'files a git thread with an unknown parent thread in its folder',
      [
        folderRecord({ id: 'dev' }),
        folderRecord({ id: 'wt', parentId: 'dev', parentThreadId: 'gone', forThread: 'k' }),
      ],
      [threadRecord({ thread: 'k', folderId: 'wt', parentThreadId: 'gone' })],
      ['chat:k<dev', 'folder:dev<'],
    ],
    [
      'files git threads below a worktree thread and below a branch row’s thread',
      [
        folderRecord({ id: 'dev', forThread: 'lead', style: { label: 'Dev', titleFrom: 'label' } }),
        folderRecord({ id: 'g', parentId: 'dev', forThread: 'peer' }),
        folderRecord({ id: 'wt', parentId: 'dev', parentThreadId: 'peer', forThread: 'k' }),
        folderRecord({ id: 'notes', parentId: 'dev' }),
        folderRecord({ id: 'side', parentId: 'notes', parentThreadId: 'lead', forThread: 'f' }),
      ],
      [
        threadRecord({ thread: 'lead', folderId: 'dev' }),
        threadRecord({ thread: 'peer', folderId: 'g' }),
        threadRecord({ thread: 'k', folderId: 'wt', parentThreadId: 'peer' }),
        threadRecord({ thread: 'f', folderId: 'side', parentThreadId: 'lead' }),
      ],
      ['chat:f<lead', 'chat:k<peer', 'chat:peer<lead', 'folder:lead<', 'folder:notes<lead'],
    ],
    [
      'files a folder from a daemon that names no parent thread in its folder',
      [folderRecord({ id: 'dev' }), folderRecord({ id: 'wt', parentId: 'dev', forThread: 'k' })],
      [threadRecord({ thread: 'k', folderId: 'wt' })],
      ['chat:k<dev', 'folder:dev<'],
    ],
  ])('%s', (_, folders, threads, expected) => {
    expect(outline(spaceTree(folders, threads, [])).sort()).toEqual(expected)
  })

  it('orders siblings by order, then folder, thread folder, thread, then age and id', () => {
    const rows = spaceTree(
      [
        folderRecord({ id: 'owned', forThread: 'mine', order: 1 }),
        folderRecord({ id: 'plain', order: 1 }),
        folderRecord({ id: 'first', order: 0 }),
      ],
      [
        threadRecord({ thread: 'young', order: 1, createdAt: '2026-02-01T00:00:00Z' }),
        threadRecord({ thread: 'old', order: 1, createdAt: '2026-01-01T00:00:00Z' }),
        threadRecord({ thread: 'mine', order: 9 }),
      ],
      [],
    )
    expect(rows.map((r) => r.id)).toEqual(['first', 'plain', 'mine', 'old', 'young'])
  })

  it('draws a thread folder and its thread as one row at the folder, with both sets of children', () => {
    const rows = spaceTree(
      [
        folderRecord({ id: 'top' }),
        folderRecord({ id: 'owned', forThread: 'mine', parentId: 'top', order: 3 }),
        folderRecord({ id: 'inside', parentId: 'owned' }),
      ],
      [
        threadRecord({ thread: 'mine', title: 'Fix it', order: 9 }),
        threadRecord({ thread: 'child', parentThreadId: 'mine' }),
      ],
      [],
    )
    expect(outline(rows).sort()).toEqual([
      'chat:child<mine',
      'chat:mine<top',
      'folder:inside<mine',
      'folder:top<',
    ])
    expect(rows.find((r) => r.id === 'mine')).toMatchObject({ label: 'Fix it', order: 3 })
  })

  it('keeps a labelled thread folder a folder row under its own label', () => {
    const rows = spaceTree(
      [folderRecord({ id: 'o', forThread: 't', style: { label: 'Branch', titleFrom: 'label' } })],
      [threadRecord({ thread: 't', title: 'Fix it' })],
      [],
    )
    expect(rows).toMatchObject([{ id: 't', kind: 'folder', label: 'Branch' }])
  })

  it('leaves out a detached folder, shows busy as running and a failed one with its reason', () => {
    const rows = spaceTree(
      [
        folderRecord({ id: 'away', detached: true }),
        folderRecord({ id: 'busy', state: { kind: 'busy' } }),
        folderRecord({ id: 'bad', state: { kind: 'failed', reason: 'no disk' } }),
      ],
      [threadRecord({ thread: 'r', state: 'running' })],
      [],
    )
    expect(rows.map((r) => [r.id, r.working, r.failure])).toEqual([
      ['bad', false, 'no disk'],
      ['busy', true, undefined],
      ['r', true, undefined],
    ])
  })

  it('draws a create whose thread has not arrived, and drops it once it has', () => {
    const pending = pendingThreads([create({ folderId: 'f' })], 's1')
    const before = spaceTree([folderRecord({ id: 'f' })], [], pending)
    expect(before.find((r) => r.id === 'new')).toMatchObject({ parentId: 'f', working: true })
    const after = spaceTree([], [threadRecord({ thread: 'new', title: 'Real' })], pending)
    expect(after).toMatchObject([{ id: 'new', label: 'Real' }])
  })
})

describe('the rows of a gone folder', () => {
  const gone = (id: string, order: number, parentId?: string) =>
    folderRecord({ id, order, parentId, detached: true })
  const row = (thread: string, order: number, folderId?: string) =>
    threadRecord({ thread, order, folderId })
  const repo = folderRecord({ id: 'repo' })
  const drawn = (folders: ReturnType<typeof folderRecord>[], threads: ReturnType<typeof row>[]) =>
    spaceTree([repo, ...folders], threads, [])
      .filter((r) => r.parentId === 'repo')
      .map((r) => `${r.order}:${r.id}`)
  const block = [row('g1', 0, 'g'), row('g2', 1, 'g')]

  it.each([
    [
      'a gone folder that stood first',
      [gone('g', 0, 'repo')],
      [...block, row('a', 1, 'repo')],
      ['0:g1', '1:g2', '2:a'],
    ],
    [
      'a gone folder that stood last',
      [gone('g', 1, 'repo')],
      [row('a', 0, 'repo'), ...block],
      ['0:a', '1:g1', '2:g2'],
    ],
    [
      'two gone folders side by side',
      [gone('g', 1, 'repo'), gone('h', 2, 'repo')],
      [row('a', 0, 'repo'), ...block, row('h1', 0, 'h'), row('b', 3, 'repo')],
      ['0:a', '1:g1', '2:g2', '3:h1', '4:b'],
    ],
    [
      'a gone folder inside a gone folder',
      [gone('g', 1, 'repo'), gone('h', 1, 'g')],
      [
        row('a', 0, 'repo'),
        row('g1', 0, 'g'),
        row('h1', 0, 'h'),
        row('g2', 2, 'g'),
        row('b', 2, 'repo'),
      ],
      ['0:a', '1:g1', '2:h1', '3:g2', '4:b'],
    ],
    [
      'a gone folder without threads',
      [gone('g', 1, 'repo')],
      [row('a', 0, 'repo'), row('b', 2, 'repo')],
      ['0:a', '2:b'],
    ],
  ])('%s', (_, folders, threads, expected) => {
    expect(drawn(folders, threads)).toEqual(expected)
  })

  it('a reattached folder', () => {
    const back = folderRecord({ id: 'g', order: 1, parentId: 'repo' })
    const rows = spaceTree([repo, back], [row('a', 0, 'repo'), ...block], [])
    expect(rows.filter((r) => r.parentId === 'g').map((r) => `${r.order}:${r.id}`)).toEqual([
      '0:g1',
      '1:g2',
    ])
    expect(drawn([back], [row('a', 0, 'repo'), ...block])).toEqual(['0:a', '1:g'])
  })
})
