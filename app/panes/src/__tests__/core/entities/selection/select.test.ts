import { beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import { entityStore } from '@/core/entities/entity/entity-store'
import {
  readSelect,
  selectHomeTrees,
  selectProjectsSynced,
  selectWorkspaces,
  useSelect,
} from '@/core/entities/selection/select'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
  workspaceDTO,
  putEntities,
  type Chat,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const HOME_CHAT: Chat = { id: 'c-home', title: 'c-home', order: 0 }
const WORKSPACE = workspaceDTO({ id: 'ws-a', localPath: '/a' })

describe('sidebar selectors over the entity store', () => {
  beforeEach(() => {
    putEntities('workspace', [WORKSPACE])
    seedHomeTree('p1', { chats: [HOME_CHAT], folders: [] })
  })

  it.each([
    ['selectWorkspaces', () => readSelect(selectWorkspaces)],
    ['selectHomeTrees', () => readSelect(selectHomeTrees)],
  ])('%s answers the same value while nothing changes', (_name, read) => {
    expect(read()).toBe(read())
  })

  it('selectHomeTrees gives every project a home tree, even an empty one', () => {
    seedProjects([projectDTO({ id: 'p1' }), projectDTO({ id: 'p3' })])
    const trees = readSelect(selectHomeTrees)
    expect(trees.p1?.chats.map((c) => c.id)).toEqual(['c-home'])
    expect(trees.p3).toEqual({ chats: [], folders: [] })
  })

  it('selectProjectsSynced holds once the projects scope lands, and only then', () => {
    expect(readSelect(selectProjectsSynced)).toBe(true)
    resetEntities()
    expect(readSelect(selectProjectsSynced)).toBe(false)
  })

  it('useSelect re-renders only when its answer changes identity', () => {
    let renders = 0
    const { result } = renderHook(() => {
      renders++
      return useSelect((s) => selectWorkspaces(s)['ws-a']?.localPath)
    })
    expect(result.current).toBe('/a')
    const before = renders

    act(() => seedHomeTree('p2', { chats: [], folders: [] }))
    expect(result.current).toBe('/a')
    expect(renders).toBe(before)

    act(() => putEntities('workspace', [{ ...WORKSPACE, localPath: '/b' }]))
    expect(result.current).toBe('/b')
    expect(renders).toBe(before + 1)
  })

  it('useSelect lets go of the store on unmount', () => {
    const released = vi.fn()
    const subscribe = entityStore.subscribe
    vi.spyOn(entityStore, 'subscribe').mockImplementation((listener) => {
      const stop = subscribe(listener)
      return () => (released(), stop())
    })
    const { unmount } = renderHook(() => useSelect(selectWorkspaces))
    unmount()
    expect(released).toHaveBeenCalledTimes(1)
    vi.restoreAllMocks()
  })
})
