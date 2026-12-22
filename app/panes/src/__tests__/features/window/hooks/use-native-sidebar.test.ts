import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/types/screen/native-sidebar'
import { useMobileScreenStore } from '@/features/window/stores/layout/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { Project } from '@/lib/project/project'
import { entityStore } from '@/core/entities/entity/entity-store'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { useSettingsStore } from '@/features/settings/store'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  projectDTO,
  seedHome,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'

const chrome = vi.hoisted(() => ({
  pushed: [] as NativeSidebar[],
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  setNativeSidebar: (sidebar: NativeSidebar) => chrome.pushed.push(sidebar),
  onNativeChromeIntent: (cb: (intent: NativeChromeIntent) => void) => {
    chrome.listeners.add(cb)
    return () => chrome.listeners.delete(cb)
  },
}))
const navigate = vi.hoisted(() => vi.fn(async () => {}))
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => navigate,
}))

const { useNativeSidebar } = await import('@/features/window/hooks/use-native-sidebar')

const projects: Project[] = [projectDTO({ id: 'p1', name: 'Crowbar Seed', hostId: 'h1' })]
const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))
const last = () => chrome.pushed.at(-1)!

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  navigate.mockClear()
  resetWindowPaneStoreForTests()
  resetHostWorld()
  resetOperations()
  seedProjects(projects)
  seedHome('p1', 'home-1')
  seedHomeTree('p1', {
    folders: [{ id: 'f-1', repoId: '', name: 'Ideas', order: 0 }],
    chats: [
      { id: 'c-a', repoId: '', title: 'Alpha', order: 1, workspaceId: 'home-1' },
      { id: 'c-b', repoId: '', parentId: 'f-1', title: '', order: 0, workspaceId: 'home-1' },
    ],
  })
  useMobileScreenStore.setState({ screen: 'chat', chatListOpen: true })
  useUIState.setState({ isSettingsOpen: false })
})

const mount = (onSelectProject = vi.fn()) =>
  renderHook(() => useNativeSidebar({ activeProjectId: 'p1', projects, onSelectProject }))

describe('useNativeSidebar', () => {
  it('pushes the active project’s threads and folders, and an empty list when it goes', () => {
    const { unmount } = mount()
    expect(last().activeProjectId).toBe('p1')
    expect(last().projects).toEqual(projects)
    expect(last().rows.map((r) => [r.id, r.kind, r.parentId, r.label])).toEqual([
      ['f-1', 'folder', null, 'Ideas'],
      ['c-b', 'chat', 'f-1', 'Untitled chat'],
      ['c-a', 'chat', null, 'Alpha'],
    ])
    unmount()
    expect(last()).toEqual({
      focusedChatId: null,
      activeProjectId: null,
      projects: [],
      hosts: [],
      rows: [],
      active: [],
      collapsed: [],
      readout: null,
    })
  })

  it('pushes the build readout with each paired host’s net state, or none while it is off', () => {
    useSettingsStore.setState((state) => {
      state.settings.buildBadgeOverride = 'beta'
      state.settings.buildReadout = true
    })
    pairRemoteHost('h1', 'lab')
    const { unmount } = mount()
    expect(last().readout?.lines.build).toBe('beta 0.0.0-beta.1')
    expect(last().readout?.hosts).toEqual([{ name: 'lab', net: 'idle' }])
    unmount()
    useSettingsStore.setState((state) => {
      state.settings.buildReadout = false
    })
    mount()
    expect(last().readout).toBeNull()
  })

  it('marks the focused chat as the one with a view', () => {
    mount()
    act(() =>
      windowPaneStore
        .getState()
        .paneActions.openChat('c-a', { projectId: 'p1', workspaceId: 'home-1' }),
    )
    expect(last().focusedChatId).toBe('c-a')
    expect(
      last()
        .rows.filter((r) => r.hasView)
        .map((r) => r.id),
    ).toEqual(['c-a'])
  })

  it('folds a row the page asks to fold, and unfolds it on the next ask', () => {
    mount()
    send({ type: 'toggleFold', id: 'f-1' })
    expect(last().collapsed).toEqual(['f-1'])
    send({ type: 'toggleFold', id: 'f-1' })
    expect(last().collapsed).toEqual([])
  })

  it('opens a chosen chat in the project home and puts the list away', () => {
    mount()
    send({ type: 'selectRow', id: 'c-a' })
    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/home',
      params: { projectId: 'p1' },
    })
    expect(useMobileScreenStore.getState().chatListOpen).toBe(false)
  })

  it('opens a new thread in the project home', () => {
    mount()
    send({ type: 'newThread' })
    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/home',
      params: { projectId: 'p1' },
    })
  })

  it('switches project', () => {
    const onSelectProject = vi.fn()
    mount(onSelectProject)
    send({ type: 'selectProject', id: 'p1' })
    expect(onSelectProject).toHaveBeenCalledWith('p1')
  })

  describe('host filter', () => {
    const on = (id: string, hostId: string, lastActivity: number) =>
      ({ id, name: id, hostId, lastActivity: new Date(lastActivity) }) as Project
    const spread = [on('p1', 'local', 0), on('p2', 'h1', 1), on('p3', 'h1', 2)]
    const mountSpread = (activeProjectId: string, onSelectProject = vi.fn()) =>
      renderHook(
        (props: { active: string }) =>
          useNativeSidebar({ activeProjectId: props.active, projects: spread, onSelectProject }),
        { initialProps: { active: activeProjectId } },
      )

    beforeEach(() => pairRemoteHost('h1', 'lab'))

    it('pushes the active project’s host, and the hosts to choose from, while none is chosen', () => {
      const { result } = mountSpread('p1')
      expect(result.current.shownHost).toBe('local')
      expect(last().projects.map((p) => p.id)).toEqual(['p1'])
      expect(last().hosts.map((h) => h.id)).toEqual(['local', 'h1'])
    })

    it('opens the chosen host’s latest project and says so in the next push', () => {
      const onSelectProject = vi.fn()
      const { rerender } = mountSpread('p1', onSelectProject)
      send({ type: 'selectHost', id: 'h1' })
      expect(onSelectProject).toHaveBeenCalledExactlyOnceWith('p3')
      rerender({ active: 'p3' })
      expect(last().projects.map((p) => p.id)).toEqual(['p2', 'p3'])
    })
  })

  it.each([
    {
      title: 'opens Settings over a closed list',
      intent: { type: 'openSettings' } as NativeChromeIntent,
      opened: () => useUIState.getState().isSettingsOpen,
    },
    {
      title: 'opens the host picker over a closed list',
      intent: { type: 'openHostPicker' } as NativeChromeIntent,
      opened: () => useUIState.getState().isHostPickerOpen,
    },
  ])('$title', ({ intent, opened }) => {
    mount()
    send(intent)
    expect(opened()).toBe(true)
    expect(useMobileScreenStore.getState().chatListOpen).toBe(false)
  })

  it('opens pairing for Add host and puts the host picker and Settings away', () => {
    useUIState.setState({ isHostPickerOpen: true, isSettingsOpen: true })
    mount()
    send({ type: 'addHost' })
    expect(useUIState.getState().isHostPickerOpen).toBe(false)
    expect(useUIState.getState().isSettingsOpen).toBe(false)
    expect(navigate).toHaveBeenCalledWith({ to: '/add-host' })
  })
  describe('running agents', () => {
    const run = () =>
      act(() => {
        const held = entityStore.getState().byKind.chat['c-a']!
        const data = { ...held.data, liveRunnerId: 'run-a' }
        streamDaemon.deliver({
          t: 'entity',
          scope: 'projects',
          kind: 'chat',
          id: 'c-a',
          v: held.v + 1,
          data,
        })
        const viewers = { viewers: 2 }
        streamDaemon.deliver({
          t: 'entity',
          scope: 'projects',
          kind: 'presence',
          id: 'c-a',
          v: 1,
          data: viewers,
        })
      })

    it('lists a running chat in the Active section', () => {
      mount()
      expect(last().active).toEqual([])
      run()
      expect(last().active).toEqual([{ id: 'c-a' }])
    })
  })

  it('hands the page each project icon as data', async () => {
    const png = new Blob([new Uint8Array([137, 80, 78, 71])], { type: 'image/png' })
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({ ok: true, blob: async () => png })),
    )
    const withIcon = [{ ...projects[0], hostId: 'local', avatarUrl: '/v1/projects/p1/icon' }]
    seedProjects(withIcon)
    renderHook(() =>
      useNativeSidebar({ activeProjectId: 'p1', projects: withIcon, onSelectProject: vi.fn() }),
    )
    await waitFor(() => expect(last().projects[0].avatarUrl).toBe('data:image/png;base64,iVBORw=='))
    vi.unstubAllGlobals()
  })
})
