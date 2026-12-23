import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'

const { createChat, toastError } = vi.hoisted(() => ({
  createChat: vi.fn((id: string) => Promise.resolve(id)),
  toastError: vi.fn(),
}))

vi.mock('@/features/agent/api/chat/agent-chat-creates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/chat/agent-chat-creates')>()),
  createChat,
}))
vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: { error: toastError, success: vi.fn(), info: vi.fn() },
}))
import * as chatPresentation from '@/features/agent/hooks/chat/use-chat-presentation'
const presetChatLandingPresentation = vi
  .spyOn(chatPresentation, 'presetChatLandingPresentation')
  .mockImplementation(() => {})

import { createThread } from '@/__tests__/__fixtures__/chat/draft-thread'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { operationsState } from '@/core/entities/operation/list/operations'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import {
  resetEntities,
  seedRepos,
  type Repo,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { enabledProvider } from '@/components/layout/action/thread-create'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const repo = (over: Partial<Repo> = {}): Repo => ({
  id: 'r1',
  projectId: 'p1',
  name: 'crowbar',
  avatarLabel: 'C',
  avatarColor: 'bg-indigo-700',
  defaultWorkspaceId: 'home-1',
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
  return (createChat.mock.calls.at(-1) as unknown as [{ id: string }])[0].id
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

describe('starting a thread before this machine’s providers are read', () => {
  afterEach(() => vi.unstubAllGlobals())

  function sending() {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({ status: 'idle', providers: [] })
    const list = deferred<Response>()
    const fetched = vi.fn(() => list.promise)
    vi.stubGlobal('fetch', fetched)
    const sent = [createThread('ws-a', vi.fn()), createThread('ws-a', vi.fn())]
    return { list, fetched, sent: Promise.all(sent) }
  }

  const listed = (data: unknown[]) => Response.json({ success: true, data })

  it('waits for the list and then creates once, however often it was sent', async () => {
    const { list, fetched, sent } = sending()
    expect(toastError).not.toHaveBeenCalled()
    expect(createChat).not.toHaveBeenCalled()

    list.resolve(listed([{ id: 'claude', enabled: true }]))
    await sent

    expect(fetched).toHaveBeenCalledOnce()
    expect(createChat).toHaveBeenCalledOnce()
    expect(toastError).not.toHaveBeenCalled()
  })

  it('says none is enabled once the list arrives empty', async () => {
    const { list, sent } = sending()
    list.resolve(listed([]))
    await sent

    expect(createChat).not.toHaveBeenCalled()
    expect(toastError).toHaveBeenCalledExactlyOnceWith(
      'No agent provider is enabled',
      'Enable one in Settings → Providers to start a chat or fork a workspace.',
    )
  })

  it('says the host was not reached when the read fails', async () => {
    const { list, sent } = sending()
    list.resolve(Response.json({ success: false, error: 'boom' }, { status: 500 }))
    await sent

    expect(createChat).not.toHaveBeenCalled()
    expect(toastError).toHaveBeenCalledExactlyOnceWith(
      'Couldn’t reach that host',
      'Check that it is online in Settings → Hosts.',
    )
  })
})

describe('starting a thread on a real workspace', () => {
  it.each([
    ['creates a chat with the first enabled provider', [{ id: 'claude', enabled: true }]],
    [
      'passes over an enabled provider that is not installed',
      [
        { id: 'missing', enabled: true, connected: false },
        { id: 'claude', enabled: true, connected: true },
      ],
    ],
  ])('%s', async (_name, providers) => {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({ status: 'ready', providers: providers as never })

    await createThread('ws-a', vi.fn())

    expect(createChat).toHaveBeenCalledExactlyOnceWith({
      id: ANY,
      opId: ANY,
      wsId: 'ws-a',
      provider: 'claude',
      folderId: undefined,
      parentThreadId: undefined,
      surface: 'chat',
    })
  })

  it('draws the operation the Engine will send: kind thread.create under the thread id', async () => {
    seedRepos([repo({ workspaces: [{ id: 'ws-a', branch: 'alpha', age: '', order: 0 }] })])
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })

    await createThread('ws-a', vi.fn())

    const chatId = mintedChatId()
    expect(operationsState().ops[chatId]).toMatchObject({
      kind: 'thread.create',
      threadId: chatId,
      spaceId: ANY,
    })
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

    expect(createChat).toHaveBeenCalledExactlyOnceWith({
      id: ANY,
      opId: ANY,
      wsId: 'ws-a',
      provider: 'claude',
      folderId: undefined,
      parentThreadId: undefined,
      surface: 'chat',
    })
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

  it('navigates to the project home first when its workspace is not yet the active one, then opens the new thread', async () => {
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
      to: '/ide/$spaceId',
      params: { spaceId: 'p1' },
    })
    await vi.waitFor(() =>
      expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBe(mintedChatId()),
    )
  })
})
