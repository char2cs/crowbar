import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useShellRouteState } from '@/components/layout/use-shell-route-state'
import { useProjectStore } from '@/core/entities/active-project'
import { treeUiStore } from '@/features/workspace/tree/tree-ui-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/sidebar-entities'
import type { Project } from '@/lib/types'

const router = vi.hoisted(() => ({ pathname: '', navigate: vi.fn() }))
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => router.navigate,
  useRouterState: (opts?: { select?: (s: { location: { pathname: string } }) => unknown }) => {
    const state = { location: { pathname: router.pathname } }
    return opts?.select ? opts.select(state) : state
  },
}))

const project = { id: 'p1', name: 'crowbar', path: '/c', hostId: 'h1' } as unknown as Project

beforeEach(() => {
  vi.clearAllMocks()
  resetEntities()
  resetWindowPaneStoreForTests()
  seedProjects([project])
  treeUiStore.setState(treeUiStore.getInitialState(), true)
})

describe('useShellRouteState', () => {
  it.each([
    ['a workspace route', '/ide/p1/r1/ws-1', 'ws-1'],
    ['a home route', '/ide/p1/home', undefined],
  ])('reads the project and workspace off %s', (_name, pathname, workspaceId) => {
    router.pathname = pathname

    const { result } = renderHook(() => useShellRouteState())

    expect(result.current.activeProjectId).toBe('p1')
    expect(result.current.activeWorkspaceId).toBe(workspaceId)
  })

  it('has no active project off any project route', () => {
    router.pathname = '/'

    const { result } = renderHook(() => useShellRouteState())

    expect(result.current.activeProjectId).toBeUndefined()
    expect(result.current.allProjects).toHaveLength(1)
  })

  it('makes the routed project the active one and remembers it for its host', () => {
    router.pathname = '/ide/p1/r1/ws-1'

    renderHook(() => useShellRouteState())

    expect(useProjectStore.getState().activeProjectId).toBe('p1')
    expect(windowPaneStore.getState().activeProjectId).toBe('p1')
    expect(treeUiStore.getState().lastProjectByHost).toMatchObject({ h1: 'p1' })
  })

  it('opens the chats list and starts creating a space, until cancelled', () => {
    router.pathname = '/'
    treeUiStore.setState({ activeTab: 'files' })
    const { result } = renderHook(() => useShellRouteState())

    act(() => result.current.handleAddProject())

    expect(treeUiStore.getState().activeTab).toBe('chats')
    expect(result.current.creatingSpace).toBe(true)

    act(() => result.current.handleCancelCreateSpace())

    expect(result.current.creatingSpace).toBe(false)
  })

  it('goes to the selected project’s home and stops creating a space', () => {
    router.pathname = '/'
    const { result } = renderHook(() => useShellRouteState())
    act(() => result.current.handleAddProject())

    act(() => result.current.handleSelectProject('p1'))

    expect(router.navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/home',
      params: { projectId: 'p1' },
    })
    expect(result.current.creatingSpace).toBe(false)
  })
})
