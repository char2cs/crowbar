import { beforeEach, describe, expect, it, vi } from 'vitest'
import { moveRow } from '@/features/window/row-commands/row-move'
import { spaceRows } from '@/features/window/space-rows/space-rows'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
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
