import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'

const { createChat, toastError } = vi.hoisted(() => ({
  createChat: vi.fn((id: string) => Promise.resolve(id)),
  toastError: vi.fn(),
}))

vi.mock('@/features/agent/api/agent-chat-creates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/agent-chat-creates')>()),
  createChat,
}))
vi.mock('@/features/window/stores/toast-store', () => ({
  toast: { error: toastError, success: vi.fn(), info: vi.fn() },
}))
import * as chatPresentation from '@/features/agent/hooks/use-chat-presentation'
const presetChatLandingPresentation = vi
  .spyOn(chatPresentation, 'presetChatLandingPresentation')
  .mockImplementation(() => {})

import type { Repo } from '@/core/entities/repo-types'
import { createThread } from '@/__tests__/__fixtures__/draft-thread'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { useSettingsStore } from '@/features/settings/store'
import { resetOperations } from '@/__tests__/__fixtures__/operations'
import { setActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { resetEntities, seedRepos } from '@/__tests__/__fixtures__/sidebar-entities'
import { enabledProvider } from '@/components/layout/thread-create'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'

const repo = (over: Partial<Repo> = {}): Repo => ({
  id: 'r1',
  projectId: 'p1',
  name: 'crowbar',
  avatarLabel: 'C',
  avatarColor: 'bg-indigo-700',
  defaultWorkspaceId: 'home-1',
  defaultBranch: 'main',
  workspaces: [],
  folders: [],
  ...over,
})

afterEach(() => {
  useSettingsStore.setState((state) => ({
    settings: { ...state.settings, chatIsDefaultPresentation: true },
  }))
})

beforeEach(() => {
  vi.clearAllMocks()
  resetEntities()
  resetWindowPaneStoreForTests()
  resetOperations()
  useAgentProvidersStore.setState({ status: 'ready', providers: [], remote: {} })
})

const ANY = expect.any(String)

function mintedChatId(): string {
  return (createChat.mock.calls.at(-1) as unknown as [string])[0]
}

describe('starting a thread on a remote host with no provider enabled', () => {
  afterEach(() => resetHostWorld())

  it('names the host, and says its providers are enabled on it', () => {
    pairRemoteHost('h1', 'homelab')
    loadProjects(projectOn('p-remote', 'h1'))
    useAgentProvidersStore.setState({ remote: { h1: [{ id: 'codex', enabled: false }] as never } })

    expect(enabledProvider('p-remote')).toBeNull()
    expect(toastError).toHaveBeenCalledExactlyOnceWith(
      'No agent provider is enabled on homelab',
      'Enable one on homelab itself: Settings → Providers sets up only this computer.',
    )
  })
})

describe('starting a thread on a real workspace', () => {
  it('creates a chat with the first enabled provider', async () => {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })

    await createThread('ws-a', vi.fn())

    expect(createChat).toHaveBeenCalledExactlyOnceWith(ANY, ANY, 'ws-a', 'claude', 'ws-a', 'chat')
  })

  it('passes over an enabled provider that is not installed', async () => {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [
        { id: 'missing', enabled: true, connected: false },
        { id: 'claude', enabled: true, connected: true },
      ] as never,
    })

    await createThread('ws-a', vi.fn())

    expect(createChat).toHaveBeenCalledExactlyOnceWith(ANY, ANY, 'ws-a', 'claude', 'ws-a', 'chat')
  })

  it('presets the new chat onto Terminal when asked for one', async () => {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })

    await createThread('ws-a', vi.fn(), 'terminal')
    await Promise.resolve()

    await vi.waitFor(() =>
      expect(presetChatLandingPresentation).toHaveBeenCalledExactlyOnceWith(
        mintedChatId(),
        'terminal',
      ),
    )
  })

  it('lands a draft on Chat, where its first prompt is sent, for an agent with no terminal', async () => {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true, hasTerminal: false }] as never,
    })
    useSettingsStore.setState((state) => ({
      settings: { ...state.settings, chatIsDefaultPresentation: false },
    }))

    await createThread('ws-a', vi.fn())

    expect(createChat).toHaveBeenCalledExactlyOnceWith(ANY, ANY, 'ws-a', 'claude', 'ws-a', 'chat')
    await vi.waitFor(() =>
      expect(presetChatLandingPresentation).toHaveBeenCalledExactlyOnceWith(mintedChatId(), 'chat'),
    )
  })

  it('opens the new thread into a pane immediately when its workspace is already active', async () => {
    resetWindowPaneStoreForTests()
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })
    setActiveWorkspaceId('ws-a')
    const navigate = vi.fn()

    await createThread('ws-a', navigate)
    await Promise.resolve()

    await vi.waitFor(() =>
      expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBe(mintedChatId()),
    )
    expect(navigate).not.toHaveBeenCalled()
  })

  it('a thread opened while an existing chat occupies the pane survives a delayed project bootstrap', async () => {
    resetWindowPaneStoreForTests()
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })
    setActiveWorkspaceId('ws-a')
    windowPaneStore.getState().paneActions.openChat('existing-chat')
    windowPaneStore.setState((s) => ({
      views: { ...s.views, [ROOT_PANE_ID]: { ...s.views[ROOT_PANE_ID], projectId: 'p1' } },
      activeViewByProject: { ...s.activeViewByProject, p1: ROOT_PANE_ID },
    }))
    const navigate = vi.fn()

    await createThread('ws-a', navigate)
    await Promise.resolve()

    await vi.waitFor(() =>
      expect(
        Object.values(windowPaneStore.getState().panes).some((p) => p.chatId === mintedChatId()),
      ).toBe(true),
    )
    const newPane = Object.values(windowPaneStore.getState().panes).find(
      (p) => p.chatId === mintedChatId(),
    )
    expect(newPane).toBeDefined()
    expect(windowPaneStore.getState().activeViewId).toBe(newPane!.viewId)

    windowPaneStore.getState().paneActions.setActiveProject('p1')

    expect(windowPaneStore.getState().activeViewId).toBe(newPane!.viewId)
    const activePane = windowPaneStore.getState().panes[windowPaneStore.getState().activePaneId]
    expect(activePane?.chatId).toBe(mintedChatId())
  })

  it('navigates to the workspace first when it is not yet the active one, then opens the new thread', async () => {
    resetWindowPaneStoreForTests()
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })
    setActiveWorkspaceId('ws-other')
    const navigate = vi.fn(() => Promise.resolve())

    await createThread('ws-a', navigate)
    await Promise.resolve()
    await Promise.resolve()

    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/$repoId/$wsId',
      params: { projectId: 'p1', repoId: 'r1', wsId: 'ws-a' },
    })
    await vi.waitFor(() =>
      expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBe(mintedChatId()),
    )
  })
})
