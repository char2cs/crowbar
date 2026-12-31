import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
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
  resetWindowPaneStoreForTests()
  resetEntities()
  resetOperations()
  seedProjects(projects)
  seedHomeTree('p1', {
    folders: [{ id: 'f-1', repoId: '', name: 'Ideas', order: 0 }],
    chats: [{ id: 'c-a', repoId: '', title: 'Alpha', order: 1, workspaceId: 'home-1' }],
  })
})

describe('useSpaceList', () => {
  it.each([
    ['a Space’s rows in their order', 'p1', ['f-1', 'c-a']],
    ['nothing while no Space is open', null, []],
  ])('lists %s', (_name, spaceId, rows) => {
    const { result } = renderHook(() => useSpaceList(spaceId, 'local'))
    expect(result.current.map((row) => row.id)).toEqual(rows)
  })

  it('marks the thread that is open', () => {
    const { result } = renderHook(() => useSpaceList('p1', 'local'))
    act(() =>
      windowPaneStore
        .getState()
        .paneActions.openChat('c-a', { projectId: 'p1', workspaceId: 'p1' }),
    )
    expect(result.current.filter((row) => row.hasView).map((row) => row.id)).toEqual(['c-a'])
  })
})
