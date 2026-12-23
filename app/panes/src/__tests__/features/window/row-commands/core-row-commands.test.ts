import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useThreadDeleting } from '@/features/agent/pane/frame/use-thread-lifecycle'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import {
  createFolder,
  newThread,
  removeRow,
  renameRow,
} from '@/features/window/row-commands/core-row-commands'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { entityStore } from '@/core/entities/entity/entity-store'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const daemon = vi.hoisted(() => ({
  apiFetch: vi.fn(),
  startThread: vi.fn(async () => {}),
  prompt: vi.fn(async (): Promise<string | null> => null),
}))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: daemon.apiFetch }))
vi.mock('@/components/layout/action/thread-create', () => ({ startThread: daemon.startThread }))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  nativePrompt: daemon.prompt,
}))

const space = { id: 's1', hostId: 'local' }

const row = (id: string, kind: SidebarRow['kind']): SidebarRow => ({
  id,
  kind,
  parentId: null,
  order: 0,
  label: 'Ideas',
  workspaceId: null,
  working: false,
  hasView: false,
})

const facts = (over: Partial<RowFacts>): RowFacts => ({
  owner: null,
  ownerOff: false,
  ready: true,
  failed: false,
  locked: false,
  decorations: [],
  ...over,
})

const folderRow = facts({ folder: folderRecord({ id: 'f' }) })
const plainThread = facts({ thread: threadRecord({ thread: 't', folderId: 'f' }) })
const worktree = facts({
  owner: 'git',
  folder: folderRecord({ id: 'w', owner: 'git' }),
  thread: threadRecord({ thread: 't', folderId: 'outer' }),
})

const posted = () => {
  const [, init] = daemon.apiFetch.mock.calls[0] as [string, RequestInit]
  return JSON.parse(init.body as string) as { id: string; parentId: string }
}

beforeEach(() => {
  vi.clearAllMocks()
  daemon.apiFetch.mockResolvedValue({})
  resetEntities()
})

describe('row commands', () => {
  it.each([
    ['inside a folder', row('f', 'folder'), folderRow, 'f'],
    ['at the top from a plain thread', row('t', 'chat'), plainThread, ''],
    ['inside a worktree from its thread', row('t', 'chat'), worktree, 'w'],
  ])('makes a new folder %s', async (_, held, known, parentId) => {
    await createFolder(space, held, known)
    expect(posted().parentId).toBe(parentId)
  })

  it('takes a new folder back when the daemon refuses it', async () => {
    daemon.apiFetch.mockRejectedValue(new Error('no'))
    await createFolder(space, row('f', 'folder'), folderRow)
    expect(entityStore.getState().byKind.folder[posted().id]).toBeUndefined()
  })

  it.each([
    ['a folder', row('f', 'folder'), folderRow, 'f', undefined],
    ['a thread in a folder', row('t', 'chat'), plainThread, 'f', 't'],
    ['a worktree’s thread', row('t', 'chat'), worktree, 'outer', 't'],
  ])('drafts a thread under %s', (_, held, known, folderId, parentThreadId = '') => {
    const open = vi.fn()

    newThread(space, held, known, open)

    expect(open).toHaveBeenCalledExactlyOnceWith({
      spaceId: 's1',
      folderId,
      parentThreadId,
      mode: 'new',
    })
    expect(daemon.apiFetch).not.toHaveBeenCalled()
  })

  it.each([
    ['a cancelled prompt', null],
    ['an empty name', '  '],
    ['the same name', 'Ideas'],
  ])('renames nothing after %s', async (_, answer) => {
    daemon.prompt.mockResolvedValue(answer)
    await renameRow(space, row('f', 'folder'), folderRow)
    expect(daemon.apiFetch).not.toHaveBeenCalled()
  })

  it('hides the thread’s pane at once on a row-menu delete and shows it when refused', async () => {
    const answer = deferred<unknown>()
    daemon.apiFetch.mockReturnValue(answer.promise)
    const deleting = renderHook(() => useThreadDeleting('t')).result

    let removed = Promise.resolve()
    act(() => {
      removed = removeRow(space, row('t', 'chat'), plainThread)
    })
    expect(deleting.current).toBe(true)

    await act(async () => {
      answer.reject(new Error('refused'))
      await removed
    })
    expect(deleting.current).toBe(false)
  })
})
