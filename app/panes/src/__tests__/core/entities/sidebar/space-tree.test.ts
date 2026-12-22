import { describe, expect, it } from 'vitest'
import { pendingThreads, spaceTree } from '@/core/entities/sidebar/space-tree'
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
  it('files a thread under its parent thread, else its folder, a folder under its parent', () => {
    const rows = spaceTree(
      [folderRecord({ id: 'f' }), folderRecord({ id: 'g', parentId: 'f' })],
      [
        threadRecord({ thread: 't', folderId: 'g' }),
        threadRecord({ thread: 'u', folderId: 'f', parentThreadId: 't' }),
        threadRecord({ thread: 'w', folderId: 'f', parentThreadId: 'gone' }),
      ],
      [],
    )
    expect(outline(rows).sort()).toEqual([
      'chat:t<g',
      'chat:u<t',
      'chat:w<f',
      'folder:f<',
      'folder:g<f',
    ])
  })

  it('puts a missing parent and every member of a cycle at the root', () => {
    const rows = spaceTree(
      [folderRecord({ id: 'x', parentId: 'y' }), folderRecord({ id: 'y', parentId: 'x' })],
      [threadRecord({ thread: 't', folderId: 'nowhere' })],
      [],
    )
    expect(rows.map((r) => r.parentId)).toEqual([null, null, null])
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
    expect(pendingThreads([create()], 's2')).toEqual([])
    const before = spaceTree([folderRecord({ id: 'f' })], [], pending)
    expect(before.find((r) => r.id === 'new')).toMatchObject({ parentId: 'f', working: true })
    const after = spaceTree([], [threadRecord({ thread: 'new', title: 'Real' })], pending)
    expect(after).toMatchObject([{ id: 'new', label: 'Real' }])
  })

  it.each([
    [{ state: 'cancelled' }, 0],
    [{ state: 'lapsed' }, 0],
    [{ dismissed: true }, 0],
    [{ kind: 'git.push' }, 0],
    [{ state: 'failed', error: { code: 'internal', message: 'no' } }, 1],
    [{ state: 'failed', local: true }, 0],
  ] as const)('draws %j %i times', (over, drawn) => {
    expect(pendingThreads([create(over)], 's1')).toHaveLength(drawn)
  })
})
