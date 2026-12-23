import { beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import { entityStore } from '@/core/entities/entity/entity-store'
import {
  readSelect,
  selectTrees,
  selectSpacesSynced,
  selectRoots,
  useSelect,
} from '@/core/entities/selection/select'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
  putEntities,
  type Chat,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const HOME_CHAT: Chat = { id: 'c-home', title: 'c-home', order: 0 }
const SPACE = projectDTO({ id: 'ws-a', root: '/a' })

describe('sidebar selectors over the entity store', () => {
  beforeEach(() => {
    putEntities('space', [SPACE])
    seedHomeTree('p1', { chats: [HOME_CHAT], folders: [] })
  })

  it.each([
    ['selectRoots', () => readSelect(selectRoots)],
    ['selectTrees', () => readSelect(selectTrees)],
  ])('%s answers the same value while nothing changes', (_name, read) => {
    expect(read()).toBe(read())
  })

  it('selectTrees gives every Space a tree, even an empty one', () => {
    seedProjects([projectDTO({ id: 'p1' }), projectDTO({ id: 'p3' })])
    const trees = readSelect(selectTrees)
    expect(trees.p1?.map((row) => row.id)).toEqual(['c-home'])
    expect(trees.p3).toEqual([])
  })

  it('selectSpacesSynced holds once the spaces scope lands, and only then', () => {
    expect(readSelect(selectSpacesSynced)).toBe(true)
    resetEntities()
    expect(readSelect(selectSpacesSynced)).toBe(false)
  })

  it('useSelect re-renders only when its answer changes identity', () => {
    let renders = 0
    const { result } = renderHook(() => {
      renders++
      return useSelect((s) => selectRoots(s)['ws-a']?.path)
    })
    expect(result.current).toBe('/a')
    const before = renders

    act(() => seedHomeTree('p2', { chats: [], folders: [] }))
    expect(result.current).toBe('/a')
    expect(renders).toBe(before)

    act(() => putEntities('space', [{ ...SPACE, root: '/b' }]))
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
    const { unmount } = renderHook(() => useSelect(selectRoots))
    unmount()
    expect(released).toHaveBeenCalledTimes(1)
    vi.restoreAllMocks()
  })
})
