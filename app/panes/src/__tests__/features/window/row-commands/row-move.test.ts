import { beforeEach, describe, expect, it, vi } from 'vitest'
import { moveRow } from '@/features/window/row-commands/row-move'
import { spaceRows } from '@/features/window/space-rows/space-rows'
import { treeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'
import { ALL_MODES } from '@/components/tree-dnd/policy/drop-core'
import { treeLocks } from '@/features/window/row-commands/row-intents'
import { spaceTree } from '@/core/entities/sidebar/tree/space-tree'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const daemon = vi.hoisted(() => ({ apiFetch: vi.fn(), placed: vi.fn(async () => ({})) }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: daemon.apiFetch }))
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  setChatPlacement: daemon.placed,
}))

const space = { id: 's1', hostId: 'local' }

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

const listed = (moved: Partial<TreeRow> = {}) => {
  const { byKind } = entityStore.getState()
  const rows = [
    tree('f', { kind: 'folder' }),
    tree('a', { parentId: 'f', ...moved }),
    tree('t', { order: 1 }),
  ]
  return spaceRows({
    spaceId: 's1',
    hostId: 'local',
    tree: rows,
    folders: byKind.folder,
    threads: byKind.thread,
    decorations: undefined,
    operations: {},
  })
}

const thread = (id: string) => entityStore.getState().byKind.thread[id]!.data

beforeEach(() => {
  vi.clearAllMocks()
  daemon.apiFetch.mockResolvedValue({})
  resetEntities()
  putEntities('folder', [folderRecord({ id: 'f' })])
  putEntities('thread', [
    threadRecord({ thread: 'a', folderId: 'f' }),
    threadRecord({ thread: 't', order: 1 }),
  ])
})

describe('moveRow', () => {
  it.each([
    ['into a thread', 'into', { parentId: 't', index: 0 }, { parentThreadId: 't' }],
    ['out of a folder', 'before', { parentId: '', index: 1 }, { parentThreadId: undefined }],
  ] as const)('moves a thread %s', async (_, mode, placement, under) => {
    await moveRow(space, listed(), { subjectId: 'a', targetId: 't', mode })

    expect(daemon.placed).toHaveBeenCalledWith('s1', 'a', expect.objectContaining(placement))
    expect(thread('a')).toMatchObject(under)
  })

  it('keeps the rows of a gone folder together when a row is dropped between them', async () => {
    putEntities('folder', [folderRecord({ id: 'g', order: 0, detached: true })])
    putEntities('thread', [
      threadRecord({ thread: 'g1', folderId: 'g', order: 0 }),
      threadRecord({ thread: 'g2', folderId: 'g', order: 1 }),
      threadRecord({ thread: 't', order: 1 }),
    ])
    const { byKind } = entityStore.getState()
    const rows = spaceRows({
      spaceId: 's1',
      hostId: 'local',
      tree: [tree('g1'), tree('g2', { order: 1 }), tree('t', { order: 2 })],
      folders: byKind.folder,
      threads: byKind.thread,
      decorations: undefined,
      operations: {},
    })

    await moveRow(space, rows, { subjectId: 't', targetId: 'g2', mode: 'before' })

    expect(daemon.placed).toHaveBeenCalledWith('s1', 't', expect.objectContaining({ index: 1 }))
    expect(entityStore.getState().byKind.folder.g!.data.order).toBe(0)
    expect([thread('g1').order, thread('g2').order, thread('t').order]).toEqual([0, 1, 1])
  })

  it('moves a folder by its own call, naming the container only when it changes', async () => {
    await moveRow(space, listed(), { subjectId: 'f', targetId: 't', mode: 'into' })

    const [path, init] = daemon.apiFetch.mock.calls[0] as [string, RequestInit]
    expect(path).toBe('/v1/spaces/s1/folders/f')
    expect(JSON.parse(init.body as string)).toEqual({ order: 0, parentId: 't' })
    expect(daemon.placed).not.toHaveBeenCalled()
  })

  it('leaves a working thread where the server holds it until the move lands', async () => {
    await moveRow(space, listed({ working: true }), {
      subjectId: 'a',
      targetId: 't',
      mode: 'into',
    })

    expect(daemon.placed).toHaveBeenCalledWith('s1', 'a', expect.anything())
    expect(thread('a')).toMatchObject({ folderId: 'f' })
    expect(thread('a').parentThreadId).toBeUndefined()
  })

  it('puts every shifted row back when the move is refused', async () => {
    daemon.placed.mockRejectedValueOnce(new Error('no'))
    const before = entityStore.getState().byKind

    await moveRow(space, listed(), { subjectId: 'a', targetId: 't', mode: 'after' })

    expect(entityStore.getState().byKind.thread).toEqual(before.thread)
    expect(entityStore.getState().byKind.folder).toEqual(before.folder)
  })
})

const git = (id: string, over: Partial<Folder>) => folderRecord({ id, owner: 'git', ...over })

const branches = (worktree: Partial<Folder> = {}) => {
  resetEntities()
  const style = { label: 'Dev', titleFrom: 'label' }
  putEntities('folder', [
    git('dev', { forThread: 'lead', style }),
    git('wt', { parentId: 'dev', forThread: 'owner', ...worktree }),
    git('wt2', { parentId: 'dev', forThread: 'peer', order: 1 }),
    folderRecord({ id: 'notes', parentId: 'dev', order: 2 }),
  ])
  putEntities('thread', [
    threadRecord({ thread: 'lead', folderId: 'dev' }),
    threadRecord({ thread: 'owner', folderId: 'wt', parentThreadId: worktree.parentThreadId }),
    threadRecord({ thread: 'peer', folderId: 'wt2' }),
    threadRecord({ thread: 'plain', folderId: 'dev', order: 3 }),
  ])
}

const drawn = () => {
  const { byKind } = entityStore.getState()
  const folders = Object.values(byKind.folder).map((held) => held.data)
  const threads = Object.values(byKind.thread).map((held) => held.data)
  return spaceRows({
    spaceId: 's1',
    hostId: 'local',
    tree: spaceTree(folders, threads, []),
    folders: byKind.folder,
    threads: byKind.thread,
    decorations: undefined,
    operations: {},
  })
}

const parentOf = (id: string) => drawn().rows.find((row) => row.id === id)?.parentId

const folder = (id: string) => entityStore.getState().byKind.folder[id]!.data

const sent = () => {
  const [, init] = daemon.apiFetch.mock.calls[0] as [string, RequestInit]
  return JSON.parse(init.body as string) as { parentId?: string; order: number }
}

const under = { parentThreadId: 'plain' }

describe('a dropped worktree row', () => {
  it.each([
    ['a plain thread', {}, 'plain', 'plain', ['dev', 'plain']],
    ['a worktree thread', {}, 'peer', 'peer', ['wt2', 'peer']],
    ['a labelled branch row', under, 'lead', 'dev', ['dev', undefined]],
    ['a folder', under, 'notes', 'notes', ['notes', undefined]],
  ] as const)('onto %s names it and is drawn there at once', async (_, from, over, to, filed) => {
    branches(from)

    const moving = moveRow(space, drawn(), { subjectId: 'owner', targetId: over, mode: 'into' })

    expect(parentOf('owner')).toBe(over)
    expect([folder('wt').parentId, folder('wt').parentThreadId]).toEqual(filed)
    await moving
    expect(sent().parentId).toBe(to)
    expect(parentOf('owner')).toBe(over)
  })

  it.each([
    ['notes', 'owner', { order: 1, parentId: 'owner' }],
    ['peer', 'peer', { order: 1, parentId: 'owner' }],
  ])('%s lands between both kinds of rows below a worktree and stays', async (id, row, body) => {
    branches()
    putEntities('thread', [
      threadRecord({ thread: 'hung', folderId: 'wt', parentThreadId: 'owner' }),
      threadRecord({ thread: 'filed', folderId: 'wt', order: 2 }),
    ])
    putEntities('folder', [folderRecord({ id: 'drawer', parentId: 'wt', order: 1 })])
    const below = () => drawn().rows.flatMap((r) => (r.parentId === 'owner' ? [r.id] : []))
    const git = row === 'peer'

    await moveRow(space, drawn(), { subjectId: id, targetId: 'drawer', mode: 'before' })

    expect(below()).toEqual(['hung', id, 'drawer', 'filed'])
    expect(sent()).toEqual(body)
    const at = { parentId: 'wt', order: 1, parentThreadId: git ? 'owner' : undefined }
    putEntities('folder', [
      folderRecord({ id: git ? 'wt2' : id, forThread: git ? id : undefined, ...at }),
    ])
    expect(below()).toEqual(['hung', id, 'drawer', 'filed'])
  })

  it('goes back when the daemon refuses it', async () => {
    branches()
    daemon.apiFetch.mockRejectedValueOnce(new Error('no'))

    await moveRow(space, drawn(), { subjectId: 'owner', targetId: 'plain', mode: 'into' })

    expect(parentOf('owner')).toBe('lead')
    expect(folder('wt').parentThreadId).toBeUndefined()
  })

  it('reordered below a thread stays below it and names no parent', async () => {
    branches(under)
    putEntities('folder', [
      git('gone', { parentId: 'dev', detached: true, order: 7 }),
      git('wt2', { parentId: 'gone', forThread: 'peer', parentThreadId: 'plain', order: 1 }),
    ])

    await moveRow(space, drawn(), { subjectId: 'owner', targetId: 'peer', mode: 'after' })

    expect(sent()).toEqual({ order: 1 })
    expect(parentOf('owner')).toBe('plain')
    expect(folder('wt')).toMatchObject({ parentId: 'dev', parentThreadId: 'plain', order: 1 })
    expect([folder('wt2').order, folder('gone').order]).toEqual([0, 7])
  })

  it('is not offered to its parent thread as a place to move into', () => {
    branches(under)
    const held = drawn()

    const offered = treeDropTargets(held.rows, 'plain', treeLocks(held))!

    expect(offered.targets.owner!.modes).toEqual({ before: false, after: false, into: false })
  })

  it.each([
    ['notes', 'plain', { before: true, after: true, into: false }],
    ['notes', 'owner', { before: false, after: false, into: true }],
    ['notes', 'hung', { before: false, after: false, into: false }],
    ['notes', 'peer', ALL_MODES],
    ['notes', 'lead', ALL_MODES],
    ['peer', 'plain', ALL_MODES],
    ['peer', 'hung', ALL_MODES],
    ['spare', 'hung', ALL_MODES],
  ])('offers %s only the places on %s that can hold it', (subject, target, modes) => {
    branches(under)
    putEntities('thread', [
      threadRecord({ thread: 'hung', folderId: 'dev', parentThreadId: 'plain', order: 1 }),
      threadRecord({ thread: 'spare', folderId: 'dev', order: 4 }),
    ])
    const held = drawn()

    const offered = treeDropTargets(held.rows, subject, treeLocks(held))!

    expect(offered.targets[target]!.modes).toEqual(modes)
  })
})
