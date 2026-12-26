import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { entityStore } from '@/core/entities/entity/entity-store'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  projectDTO,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { git, pushed } from '@/__tests__/__fixtures__/entities/git-extension'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { refusal, expectReported, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
import { putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import type { LiveChat } from '@/core/entities/wire/live-chat'
import { useExtensionDialogStore } from '@/features/extension-page/dialog/dialog-store'
import {
  footerPath,
  shownQuestion,
} from '@/features/agent/composer/new-thread-footer/slot-pull/footer-question'

const chrome = vi.hoisted(() => ({
  pushed: [] as NativeSidebar[],
  prompted: vi.fn(async (): Promise<string | null> => null),
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  setNativeSidebar: (sidebar: NativeSidebar) => chrome.pushed.push(sidebar),
  nativePrompt: chrome.prompted,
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

const daemon = vi.hoisted(() => ({ apiFetch: vi.fn() }))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch: daemon.apiFetch,
}))

const { useNativeSidebar } = await import('@/features/window/hooks/use-native-sidebar')

const projects: HostedSpace[] = [projectDTO({ id: 'p1', name: 'Crowbar Seed', hostId: 'h1' })]
const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))
const last = () => chrome.pushed.at(-1)!

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  navigate.mockClear()
  daemon.apiFetch.mockReset().mockResolvedValue({})
  chrome.prompted.mockReset().mockResolvedValue(null)
  extensionStore.setState(extensionStore.getInitialState(), true)
  resetWindowPaneStoreForTests()
  resetHostWorld()
  resetOperations()
  seedProjects(projects)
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
      actions: {},
      drop: null,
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
      to: '/ide/$spaceId',
      params: { spaceId: 'p1' },
    })
    expect(useMobileScreenStore.getState().chatListOpen).toBe(false)
  })

  it('opens a new thread in the project home', () => {
    mount()
    send({ type: 'newThread' })
    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$spaceId',
      params: { spaceId: 'p1' },
    })
  })

  it('renames the space the drawer asks to rename', async () => {
    pairRemoteHost('h1')
    mount()
    send({ type: 'renameProject', id: 'p1', name: 'Renamed' })
    await waitFor(() =>
      expect(daemon.apiFetch).toHaveBeenCalledWith(
        expect.stringContaining('p1'),
        expect.objectContaining({ body: JSON.stringify({ name: 'Renamed' }) }),
      ),
    )
  })

  it('switches project', () => {
    const onSelectProject = vi.fn()
    mount(onSelectProject)
    send({ type: 'selectProject', id: 'p1' })
    expect(onSelectProject).toHaveBeenCalledWith('p1')
  })

  describe('host filter', () => {
    const on = (id: string, hostId: string) => ({ id, name: id, root: `/${id}`, order: 0, hostId })
    const spread: HostedSpace[] = [on('p1', 'local'), on('p2', 'h1'), on('p3', 'h1')]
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

    it('opens the chosen host’s first project and says so in the next push', () => {
      const onSelectProject = vi.fn()
      const { rerender } = mountSpread('p1', onSelectProject)
      send({ type: 'selectHost', id: 'h1' })
      expect(onSelectProject).toHaveBeenCalledExactlyOnceWith('p2')
      rerender({ active: 'p2' })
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
  const MOVING_RUNNER = {
    id: 'c-a',
    spaceId: 'p1',
    title: 'Alpha',
    liveRunnerId: 'run',
    pendingMove: { requestId: 'r' },
  }

  const WAITING_THREAD = threadRecord({
    thread: 'c-a',
    spaceId: 'p1',
    title: 'Alpha',
    pendingMove: 'r',
  })

  describe('the row menu', () => {
    const menuOf = (rowId: string) => (last().actions[rowId] ?? []).map((a) => a.id)
    const pick = (rowId: string, actionId: string) => send({ type: 'rowAction', rowId, actionId })
    const calls = () =>
      daemon.apiFetch.mock.calls.map(([path, init]) => {
        const { method, body } = init as RequestInit
        return [method, path, body ? (JSON.parse(body as string) as unknown) : null]
      })
    const SPACE = 'crowbar://h1/v1/spaces/p1'
    const rowIds = () => last().rows.map((r) => r.id)
    const refuse = () => daemon.apiFetch.mockRejectedValue(refusal('not now'))

    const worktree = (states: object[]) =>
      act(() => {
        const folder = folderRecord({
          id: 'w-1',
          spaceId: 'p1',
          owner: 'git',
          path: '/w',
          forThread: 'c-a',
          order: 2,
          style: { label: 'feature' },
        })
        putEntities('folder', [folder], 'h1')
        extensionStore.getState().keepContributions('h1', [git])
        extensionStore.getState().keepDecorations('h1', 'p1', { folder: { 'w-1': pushed(states) } })
      })

    beforeEach(() => pairRemoteHost('h1', 'lab'))

    it('carries each row’s menu', () => {
      mount()
      expect(menuOf('f-1')).toEqual(['new-thread', 'rename', 'new-folder', 'remove'])
      expect(menuOf('c-a')).toEqual(['new-thread', 'rename', 'new-folder', 'remove'])
    })

    it('renames a folder at once from the native prompt, and puts the name back when refused', async () => {
      const toasts = watchToasts()
      chrome.prompted.mockResolvedValue('  Plans ')
      mount()
      refuse()
      pick('f-1', 'rename')
      await waitFor(() => expectReported(toasts, 'Failed to rename folder', 'not now'))
      expect(chrome.prompted).toHaveBeenCalledWith(
        expect.objectContaining({ title: 'Rename', value: 'Ideas', confirmLabel: 'Rename' }),
      )
      expect(calls()).toEqual([['PATCH', `${SPACE}/folders/f-1`, { name: 'Plans' }]])
      expect(last().rows.find((r) => r.id === 'f-1')?.label).toBe('Ideas')
    })

    it('shows a new folder before the daemon answers', () => {
      daemon.apiFetch.mockReturnValue(new Promise(() => {}))
      mount()
      pick('f-1', 'new-folder')
      const made = last().rows.find((r) => r.label === 'New folder')!
      expect(made).toMatchObject({ kind: 'folder', parentId: 'f-1' })
      expect(calls()).toEqual([
        ['POST', `${SPACE}/folders`, { id: made.id, name: 'New folder', parentId: 'f-1' }],
      ])
    })

    it.each([
      ['a thread', 'c-b', 'threads/c-b', ['f-1', 'c-a']],
      ['a folder, moving what is inside up', 'f-1', 'folders/f-1', ['c-b', 'c-a']],
    ])('removes %s at once', (_, rowId, path, left) => {
      daemon.apiFetch.mockReturnValue(new Promise(() => {}))
      mount()
      pick(rowId, 'remove')
      expect(calls()).toEqual([['DELETE', `${SPACE}/${path}`, null]])
      expect(rowIds()).toEqual(left)
    })

    it('brings a row back and says why when its removal is refused', async () => {
      const toasts = watchToasts()
      mount()
      refuse()
      pick('c-b', 'remove')
      await waitFor(() => expectReported(toasts, 'Couldn’t remove Untitled chat', 'not now'))
      expect(rowIds()).toEqual(['f-1', 'c-b', 'c-a'])
    })

    it('cancels a pending move and kills a running agent', () => {
      mount()
      act(() => putEntities('chat', [MOVING_RUNNER as LiveChat], 'h1'))
      expect(menuOf('c-a')).toContain('cancel-move')
      pick('c-a', 'cancel-move')
      expect(menuOf('c-a')).not.toContain('cancel-move')
      expect(menuOf('c-a')).toContain('kill-agent')
      pick('c-a', 'kill-agent')
      expect(calls()).toEqual([
        ['POST', `${SPACE}/threads/c-a/move/cancel`, null],
        ['POST', `${SPACE}/threads/c-a/kill`, null],
      ])
    })

    it('cancels a move only the thread record names, and offers it again when refused', async () => {
      const toasts = watchToasts()
      mount()
      act(() => putEntities('thread', [WAITING_THREAD], 'h1'))
      expect(menuOf('c-a')).toContain('cancel-move')
      refuse()
      pick('c-a', 'cancel-move')
      expect(menuOf('c-a')).not.toContain('cancel-move')
      await waitFor(() => expectReported(toasts, 'Cancel move', 'not now'))
      expect(menuOf('c-a')).toContain('cancel-move')
    })

    it('posts an extension’s item on the row’s Space, folder and thread', () => {
      mount()
      worktree([{ id: 'git.lock' }])
      expect(menuOf('c-a')).toEqual(['new-thread', 'rename', 'new-folder', 'git.lock'])
      pick('c-a', 'git.lock')
      expect(calls()).toEqual([
        [
          'POST',
          'crowbar://h1/v1/ext/git/action',
          {
            id: 'git.lock',
            origin: 'user',
            spaceId: 'p1',
            folderId: 'w-1',
            threadId: 'c-a',
          },
        ],
      ])
    })

    it('hides a row on a held item and returns it with the daemon’s words when refused', async () => {
      const toasts = watchToasts()
      mount()
      worktree([{ id: 'git.discard' }])
      daemon.apiFetch.mockRejectedValue(refusal('2 commits are only here'))
      pick('c-a', 'git.discard')
      expect(rowIds()).not.toContain('c-a')
      await waitFor(() =>
        expectReported(toasts, 'Couldn’t Discard Alpha', '2 commits are only here'),
      )
      expect(rowIds()).toContain('c-a')
      expect(calls()[0]![2]).toMatchObject({ consent: 'keep-work-at-risk' })
    })

    it('opens the discard dialog over a closed list when work is at risk', async () => {
      const toasts = watchToasts()
      mount()
      worktree([{ id: 'git.discard' }])
      daemon.apiFetch.mockRejectedValue(refusal('work-at-risk 2 uncommitted files', 'forbidden'))
      pick('c-a', 'git.discard')

      await waitFor(() =>
        expect(useExtensionDialogStore.getState().dialog).toMatchObject({
          params: { folder: 'w-1' },
          onClose: 'git.discard-done',
        }),
      )
      expect(useMobileScreenStore.getState().chatListOpen).toBe(false)
      expect(rowIds()).toContain('c-a')
      expect(toasts).not.toHaveBeenCalled()
    })

    it('sends nothing for an item the row does not offer', () => {
      mount()
      pick('f-1', 'git.lock')
      expect(calls()).toEqual([])
    })

    it('offers the drops of the row being dragged and moves it only to one of them', () => {
      mount()
      send({ type: 'dragRow', rowId: 'c-a' })
      expect(last().drop?.subjectId).toBe('c-a')
      expect(last().drop?.targets['f-1']?.modes.into).toBe(true)
      expect(last().drop?.targets['c-a']?.modes.into).toBe(false)
      send({ type: 'moveRow', rowId: 'c-a', targetId: 'c-a', position: 'into' })
      expect(calls()).toEqual([])
      expect(last().drop).toBeNull()
      send({ type: 'moveRow', rowId: 'c-a', targetId: 'f-1', position: 'into' })
      expect(calls()).toEqual([
        [
          'PATCH',
          `${SPACE}/threads/c-a/placement`,
          { parentId: 'f-1', index: 1, requestId: expect.any(String) },
        ],
      ])
      expect(last().rows.find((r) => r.id === 'c-a')?.parentId).toBe('f-1')
    })

    it('moves a folder by its own call and puts it back when refused', async () => {
      const toasts = watchToasts()
      mount()
      refuse()
      send({ type: 'moveRow', rowId: 'f-1', targetId: 'c-a', position: 'after' })
      await waitFor(() => expectReported(toasts, 'Move', 'not now'))
      expect(calls()).toEqual([['PATCH', `${SPACE}/folders/f-1`, { order: 1 }]])
      expect(rowIds()).toEqual(['f-1', 'c-b', 'c-a'])
    })

    it('drafts a new thread under the row and sends nothing before Send', async () => {
      mount()
      pick('f-1', 'new-thread')
      expect(useMobileScreenStore.getState().chatListOpen).toBe(false)
      await waitFor(() =>
        expect(shownQuestion()).toMatchObject({ spaceId: 'p1', folderId: 'f-1', mode: 'new' }),
      )
      expect(calls()).toEqual([])
    })

    it.each(['git.import', 'git.import-branches'])(
      'drafts an importing thread with its footer from %s',
      async (actionId) => {
        mount()
        worktree([{ id: actionId }])
        pick('c-a', actionId)
        await waitFor(() =>
          expect(shownQuestion()).toMatchObject({ spaceId: 'p1', folderId: 'w-1', mode: 'import' }),
        )
        expect(footerPath(shownQuestion()!)).toContain('folder=w-1&mode=import')
        expect(useMobileScreenStore.getState().chatListOpen).toBe(false)
        expect(calls()).toEqual([])
      },
    )
  })

  describe('running agents', () => {
    const run = () =>
      act(() => {
        const held = entityStore.getState().byKind.chat['h1~c-a']!
        const data = { ...held.data, liveRunnerId: 'run-a' }
        streamDaemon.deliver({
          t: 'entity',
          scope: 'spaces',
          kind: 'chat',
          id: 'c-a',
          v: held.v + 1,
          data,
        })
        const viewers = { viewers: 2 }
        streamDaemon.deliver({
          t: 'entity',
          scope: 'spaces',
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
