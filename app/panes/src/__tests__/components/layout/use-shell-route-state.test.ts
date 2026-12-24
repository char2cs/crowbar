import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useShellRouteState } from '@/components/layout/use-shell-route-state'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useSidebarUiStore } from '@/features/window/stores/sidebar-ui-store'
import type { HostedSpace } from '@/core/entities/hosted-space'

const router = vi.hoisted(() => ({ pathname: '', navigate: vi.fn() }))
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => router.navigate,
  useRouterState: (opts?: { select?: (s: { location: { pathname: string } }) => unknown }) => {
    const state = { location: { pathname: router.pathname } }
    return opts?.select ? opts.select(state) : state
  },
}))

const project = { id: 'p1', name: 'crowbar', path: '/c', hostId: 'h1' } as unknown as HostedSpace

beforeEach(() => {
  vi.clearAllMocks()
  resetEntities()
  resetWindowPaneStoreForTests()
  seedProjects([project])
})

describe('useShellRouteState', () => {
  it.each([
    ['reads the Space off its route', '/ide/p1', 'p1'],
    ['has no active project off any project route', '/', undefined],
  ])('%s', (_, pathname, activeProjectId) => {
    router.pathname = pathname

    const { result } = renderHook(() => useShellRouteState())

    expect(result.current.activeProjectId).toBe(activeProjectId)
    expect(result.current.allProjects).toHaveLength(1)
  })

  it('remembers the routed project as its host’s last one', () => {
    router.pathname = '/ide/p1'

    renderHook(() => useShellRouteState())

    expect(useSidebarUiStore.getState().lastProjectByHost).toEqual({ h1: 'p1' })
  })

  it('makes the routed project the active one', () => {
    router.pathname = '/ide/p1'

    renderHook(() => useShellRouteState())

    expect(useProjectStore.getState().activeProjectId).toBe('p1')
    expect(windowPaneStore.getState().activeProjectId).toBe('p1')
  })

  it('starts creating a space, until cancelled', () => {
    router.pathname = '/'
    const { result } = renderHook(() => useShellRouteState())

    act(() => result.current.handleAddProject())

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
      to: '/ide/$spaceId',
      params: { spaceId: 'p1' },
    })
    expect(result.current.creatingSpace).toBe(false)
  })
})
