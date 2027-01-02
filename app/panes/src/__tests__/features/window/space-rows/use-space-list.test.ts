import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { useSpaceList } from '@/features/window/space-rows/use-space-list'
import { holdRowRemoval } from '@/lib/store/local-operations'
import type { Thread } from '@/core/entities/wire/thread'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import {
  projectDTO,
  putEntities,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const projects = [projectDTO({ id: 'p1' })]

beforeEach(() => {
  resetEntities()
  resetOperations()
  seedProjects(projects)
  seedHomeTree('p1', {
    folders: [{ id: 'f-1', repoId: '', name: 'Ideas', order: 0 }],
    chats: [{ id: 'c-a', repoId: '', title: 'Alpha', order: 1, workspaceId: 'home-1' }],
  })
})

describe('useSpaceList', () => {
  it('lists a Space’s rows with their menus, and the drops of the row being dragged', () => {
    const { result } = renderHook(() => useSpaceList('p1', 'local', projects))

    expect(result.current.snapshot.rows.map((r) => r.id)).toEqual(['f-1', 'c-a'])
    expect(Object.keys(result.current.snapshot.actions)).toEqual(['f-1', 'c-a'])
    expect(result.current.snapshot.drop).toBeNull()
    act(() => result.current.setDragged('c-a'))
    expect(result.current.snapshot.drop?.targets['f-1']?.modes.into).toBe(true)
  })

  it.each([
    [
      'parent',
      'The threads below it are removed too. Threads with their own folder move up a level.',
      ['f-1', 'c-a', 'git'],
    ],
    [
      'plain',
      'Threads with their own folder move up a level.',
      ['f-1', 'c-a', 'parent', 'parent/git'],
    ],
  ])('says what removing %s does, shows just that, and undoes it', (threadId, said, left) => {
    const thread = (id: string, over: Partial<Thread>) =>
      threadRecord({ thread: id, spaceId: 'p1', order: 2, ...over })
    putEntities('thread', [
      thread('parent', {}),
      thread('plain', { parentThreadId: 'parent' }),
      thread('git', { parentThreadId: 'plain', folderId: 'wt' }),
    ])
    const filed = { spaceId: 'p1', forThread: 'git', parentThreadId: 'plain' }
    putEntities('folder', [folderRecord({ id: 'wt', owner: 'git', ...filed })])
    const { result } = renderHook(() => useSpaceList('p1', 'local', projects))
    const shown = () =>
      result.current.snapshot.rows.map((r) => (r.parentId ? `${r.parentId}/${r.id}` : r.id))
    const whole = ['f-1', 'c-a', 'parent', 'parent/plain', 'plain/git'].sort()
    expect(shown().sort()).toEqual(whole)
    const remove = result.current.snapshot.actions[threadId]?.at(-1)
    expect(remove?.confirm?.message).toBe(`${threadId}\n\n${said}`)

    const held = { restore: () => {} }
    act(() => {
      Object.assign(held, holdRowRemoval({ kind: 'thread.remove', spaceId: 'p1', threadId }))
    })
    expect(shown()).toEqual(left)

    act(() => held.restore())
    expect(shown().sort()).toEqual(whole)
  })

  it('lists nothing while no Space is open', () => {
    const { result } = renderHook(() => useSpaceList(null, 'local', []))
    expect(result.current.snapshot.rows).toEqual([])
  })
})
