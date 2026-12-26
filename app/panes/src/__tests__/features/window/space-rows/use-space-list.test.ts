import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { useSpaceList } from '@/features/window/space-rows/use-space-list'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import {
  projectDTO,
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

  it('lists nothing while no Space is open', () => {
    const { result } = renderHook(() => useSpaceList(null, 'local', []))
    expect(result.current.snapshot.rows).toEqual([])
  })
})
