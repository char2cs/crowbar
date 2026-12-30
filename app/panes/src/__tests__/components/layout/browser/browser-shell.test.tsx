import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useScreenStore } from '@/features/window/stores/viewport/screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import { holdRowRemoval } from '@/lib/store/local-operations'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'

const router = vi.hoisted(() => ({ pathname: '/ide/p1/r1/ws-1', navigate: vi.fn() }))
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => router.navigate,
  useRouterState: (opts?: { select?: (s: { location: { pathname: string } }) => unknown }) => {
    const state = { location: { pathname: router.pathname } }
    return opts?.select ? opts.select(state) : state
  },
  Outlet: () => null,
}))
vi.mock('@/components/layout/workspace/ide-shell-workspace-content', () => ({
  IdeShellWorkspaceContent: (props: { effectiveActiveWorkspaceId: string | null }) => (
    <div data-testid="workspace-content" data-ws={props.effectiveActiveWorkspaceId ?? ''} />
  ),
}))
const { BrowserShell } = await import('@/components/layout/browser/browser-shell')

const project = { id: 'p1', name: 'crowbar', path: '/c', hostId: 'local' } as unknown as HostedSpace

beforeEach(() => {
  router.pathname = '/ide/p1'
  useScreenStore.setState({ screen: 'chat', chatListOpen: false })
  useUIState.setState({ isSettingsOpen: false })
  resetEntities()
  resetOperations()
  seedProjects([project])
})

const TARGET = { spaceId: 'p1', folderId: '', parentThreadId: '', mode: 'new' } as const

async function openChatList() {
  await act(() => vi.dynamicImportSettled())
  await act(async () => {
    fireEvent.click(screen.getByRole('button', { name: 'Open chat list' }))
    await vi.dynamicImportSettled()
  })
}

describe('BrowserShell', () => {
  it('shows the routed Space’s root as the one pane', () => {
    render(<BrowserShell />)
    expect(screen.getByTestId('workspace-content')).toHaveAttribute('data-ws', 'p1')
  })

  it('asks for the footer of the new thread it shows', async () => {
    resetWindowPaneStoreForTests()
    const read = vi.fn(async (_url: string) => Response.json({ success: true, data: [] }))
    vi.stubGlobal('fetch', read)
    render(<BrowserShell />)
    act(() => {
      const { paneActions } = windowPaneStore.getState()
      paneActions.openChat('draft-1', { projectId: 'p1', workspaceId: 'p1' })
      paneActions.holdDraftTarget('draft-1', TARGET)
    })
    const footer = expect.stringContaining('/v1/slots/new-thread.footer?space=p1')
    const asked = () => read.mock.calls.map(([url]) => url)
    await vi.waitFor(() => expect(asked()).toContainEqual(footer))
    vi.unstubAllGlobals()
    resetWindowPaneStoreForTests()
  })

  it('pushes the focused chat’s IDE, and back returns to the chat', () => {
    resetWindowPaneStoreForTests()
    act(() =>
      windowPaneStore
        .getState()
        .paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' }),
    )
    render(<BrowserShell />)
    expect(screen.queryByRole('region', { name: 'IDE' })).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: /open ide/i }))
    const ide = screen.getByRole('region', { name: 'IDE' })
    expect(ide).toBeVisible()
    expect(screen.getByRole('button', { name: /new terminal/i })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: /^back$/i }))
    expect(useScreenStore.getState().screen).toBe('chat')
    resetWindowPaneStoreForTests()
  })

  it('offers no IDE while no chat is focused', () => {
    resetWindowPaneStoreForTests()
    render(<BrowserShell />)
    expect(screen.getByRole('button', { name: /open ide/i })).toBeDisabled()
  })

  it('titles the screen with the focused chat', () => {
    resetWindowPaneStoreForTests()
    writeChat({ id: 'c1', workspaceId: 'ws-1', title: 'Fix login' })
    act(() =>
      windowPaneStore
        .getState()
        .paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' }),
    )
    render(<BrowserShell />)
    expect(screen.getByRole('heading', { level: 1, name: 'Fix login' })).toBeInTheDocument()
    resetWindowPaneStoreForTests()
  })

  it('lists the Space’s chats and opens the one chosen', async () => {
    resetWindowPaneStoreForTests()
    seedHomeTree('p1', {
      folders: [],
      chats: [{ id: 'c-a', repoId: '', title: 'Alpha', order: 1, workspaceId: 'home-1' }],
    })
    render(<BrowserShell />)
    expect(screen.queryByRole('navigation', { name: 'Chats' })).toBeNull()

    await openChatList()
    const list = screen.getByRole('navigation', { name: 'Chats' })
    fireEvent.click(within(list).getByText('Alpha'))

    expect(router.navigate).toHaveBeenCalledWith({
      to: '/ide/$spaceId',
      params: { spaceId: 'p1' },
    })
    expect(screen.queryByRole('navigation', { name: 'Chats' })).toBeNull()
    resetWindowPaneStoreForTests()
  })

  it('shows the build readout in the chat list while it is on', async () => {
    useSettingsStore.setState((state) => {
      state.settings.buildReadout = true
      state.settings.buildBadgeOverride = 'beta'
    })
    render(<BrowserShell />)
    await openChatList()
    expect(screen.getByText('beta 0.0.0-beta.1')).toBeInTheDocument()
    useSettingsStore.setState((state) => {
      state.settings.buildReadout = false
      state.settings.buildBadgeOverride = 'auto'
    })
  })

  it('closes the chat list without choosing', async () => {
    render(<BrowserShell />)
    await openChatList()
    fireEvent.click(screen.getByRole('button', { name: 'Close chat list' }))
    expect(screen.queryByRole('navigation', { name: 'Chats' })).toBeNull()
  })

  it('puts the chat list away once a chat is opened from it', () => {
    useScreenStore.setState({ chatListOpen: true })
    const { rerender } = render(<BrowserShell />)
    router.pathname = '/ide/p1/r1/ws-2'
    act(() => rerender(<BrowserShell />))
    expect(useScreenStore.getState().chatListOpen).toBe(false)
  })

  const openThread = (chatId: string) => {
    resetWindowPaneStoreForTests()
    windowPaneStore
      .getState()
      .paneActions.openChat(chatId, { projectId: 'p1', workspaceId: 'ws-1' })
    useScreenStore.setState({ chatListOpen: true })
  }

  it.each([
    { title: 'the open thread is removed', removed: 'c1' },
    { title: 'a parent takes the open thread with it', removed: 'parent' },
  ])('keeps the chat list up when $title', ({ removed }) => {
    openThread('c1')
    render(<BrowserShell />)

    act(() => {
      holdRowRemoval({ kind: 'thread.remove', spaceId: 'p1', threadId: removed })
      windowPaneStore.getState().paneActions.forgetChat('c1')
    })

    expect(useScreenStore.getState().chatListOpen).toBe(true)
  })

  it('puts the chat list away when something else is shown over a thread being removed', () => {
    openThread('c1')
    const { rerender } = render(<BrowserShell />)
    holdRowRemoval({ kind: 'thread.remove', spaceId: 'p1', threadId: 'c1' })
    router.pathname = '/ide/p2'
    act(() => rerender(<BrowserShell />))
    expect(useScreenStore.getState().chatListOpen).toBe(false)
  })

  it('draws Settings over the shell once they are opened', () => {
    useUIState.setState({ isSettingsOpen: true })
    render(<BrowserShell />)
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })
})
