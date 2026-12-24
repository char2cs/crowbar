import { act } from '@testing-library/react'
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
import * as providersApi from '@/features/agent/api/provider/agent-providers-api'
const listGlobalProviders = vi
  .spyOn(providersApi, 'listGlobalProviders')
  .mockImplementation(() => new Promise(() => {}))

import { handleCreateHomeThread as openHomeDraft } from '@/components/layout/action/home-actions'
import { startThread } from '@/components/layout/action/thread-create'
import { draftPaneId } from '@/__tests__/__fixtures__/chat/draft-thread'
import { useDraftSendingStore } from '@/components/layout/draft/draft-thread'
import { claimAutoOpen } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { destroyHostRuntime } from '@/features/hosts/host-runtime-registry'
import { proxyMarkerError } from '@/lib/api/errors'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

afterEach(() => {
  resetChatStore()
  useSettingsStore.setState((state) => ({
    settings: { ...state.settings, chatIsDefaultPresentation: true },
  }))
})

beforeEach(() => {
  vi.clearAllMocks()
  resetWindowPaneStoreForTests()
  resetEntities()
  resetOperations()
  useAgentProvidersStore.setState({ status: 'ready', providers: [], remote: {} })
})

const ANY = expect.any(String)
const mintedChatId = () => (createChat.mock.calls.at(-1) as unknown as [{ id: string }])[0].id

async function openThreadDraft(
  projectId: string,
  homeWorkspaceId: string,
  navigate: Parameters<typeof openHomeDraft>[2],
): Promise<void> {
  windowPaneStore.setState({ activeProjectId: projectId })
  await openHomeDraft(projectId, homeWorkspaceId, navigate)
}

function handleCreateHomeThread(projectId: string, homeWorkspaceId: string): Promise<void> {
  return startThread({
    inFlightKey: `thread:${projectId}`,
    projectId,
    workspaceId: homeWorkspaceId,
    presentation: 'chat',
  })
}

describe('a project-home thread started on the terminal', () => {
  it('presets Terminal when asked for one', async () => {
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })

    await startThread({
      inFlightKey: 'thread:c1',
      projectId: 'p1',
      workspaceId: 'home-ws-1',
      parentThreadId: 'c1',
      presentation: 'terminal',
    })

    expect(presetChatLandingPresentation).toHaveBeenCalledExactlyOnceWith(
      mintedChatId(),
      'terminal',
    )
  })
})

describe('handleCreateHomeThread', () => {
  afterEach(() => {
    resetWindowPaneStoreForTests()
  })

  it('creates against the resolved HOME workspace id, never a repo row', async () => {
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })

    await handleCreateHomeThread('p1', 'home-ws-1')

    expect(createChat).toHaveBeenCalledExactlyOnceWith({
      id: ANY,
      opId: ANY,
      wsId: 'home-ws-1',
      provider: 'claude',
      folderId: undefined,
      parentThreadId: undefined,
      surface: 'chat',
    })
  })

  it("starts on the user's default terminal surface, opened in the pane", async () => {
    useSettingsStore.setState((state) => ({
      settings: { ...state.settings, chatIsDefaultPresentation: false },
    }))
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [
        { id: 'claude', enabled: true, hasTerminal: true, terminalStartHere: true },
      ] as never,
    })
    setActiveWorkspaceId('home-ws-1')

    await openHomeDraft('p1', 'home-ws-1', vi.fn())

    expect(createChat).toHaveBeenCalledExactlyOnceWith({
      id: ANY,
      opId: ANY,
      wsId: 'home-ws-1',
      provider: 'claude',
      folderId: undefined,
      parentThreadId: undefined,
      surface: 'terminal',
    })
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBe(mintedChatId())
  })

  it('says why instead of silently doing nothing when no provider is enabled', async () => {
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: false }] as never,
    })

    await handleCreateHomeThread('p1', 'home-ws-1')

    expect(createChat).not.toHaveBeenCalled()
    expect(toastError).toHaveBeenCalledOnce()
  })

  it('opens a draft pane on New thread without creating a chat or a sidebar row', async () => {
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [{ id: 'claude', enabled: true }] as never,
    })

    await openThreadDraft('p1', 'home-ws-1', vi.fn())

    expect(draftPaneId()).toBeDefined()
    expect(createChat).not.toHaveBeenCalled()
  })

  it('leaves nothing behind when the draft is abandoned', async () => {
    await openThreadDraft('p1', 'home-ws-1', vi.fn())

    windowPaneStore.getState().paneActions.closePane(draftPaneId()!)

    expect(createChat).not.toHaveBeenCalled()
    expect(draftPaneId()).toBeUndefined()
  })
})

describe('a project-home thread on an install that has paired a remote host', () => {
  const offered = (id: string, enabled = true) => ({ id, enabled }) as never
  const started = () =>
    (createChat.mock.calls as unknown as [{ wsId: string; provider: string }][]).map(
      ([options]) => [options.wsId, options.provider],
    )

  beforeEach(() => {
    resetHostWorld()
    pairRemoteHost('host-1')
    loadProjects(projectOn('p-remote', 'host-1'), projectOn('p-local', 'local'))
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: [offered('claude')],
      remote: { 'host-1': [offered('codex-remote')] },
    })
  })
  afterEach(() => {
    destroyHostRuntime('host-1')
    resetHostWorld()
  })

  it('picks each project’s provider from its own host’s list', async () => {
    await handleCreateHomeThread('p-local', 'home-local')
    await handleCreateHomeThread('p-remote', 'home-remote')

    expect(started()).toEqual([
      ['home-local', 'claude'],
      ['home-remote', 'codex-remote'],
    ])
  })

  it('refuses, rather than borrowing the local list, when the remote host has none enabled', async () => {
    useAgentProvidersStore.setState({ remote: { 'host-1': [offered('codex-remote', false)] } })

    await handleCreateHomeThread('p-remote', 'home-remote')

    expect(createChat).not.toHaveBeenCalled()
    expect(toastError).toHaveBeenCalledOnce()
    expect(listGlobalProviders).not.toHaveBeenCalled()
  })

  it('reads that host’s list on the first click and starts the chat with it', async () => {
    useAgentProvidersStore.setState({ remote: {} })
    listGlobalProviders.mockResolvedValueOnce([offered('codex-remote')])

    await handleCreateHomeThread('p-remote', 'home-remote')

    expect(listGlobalProviders).toHaveBeenCalledExactlyOnceWith('host-1')
    expect(started()).toEqual([['home-remote', 'codex-remote']])
    expect(toastError).not.toHaveBeenCalled()
  })

  it.each([
    ['could not reach', new Error('offline'), 'Couldn’t reach host-1'],
    [
      'found with another identity',
      proxyMarkerError('host-identity-changed', 'host-1'),
      'host-1 is presenting a different identity — confirm it before pairing again',
    ],
  ])('names the host it %s, once however often the button is clicked', async (_, err, said) => {
    useAgentProvidersStore.setState({ remote: {} })
    listGlobalProviders.mockRejectedValueOnce(err)

    await Promise.all([
      handleCreateHomeThread('p-remote', 'home-remote'),
      handleCreateHomeThread('p-remote', 'home-remote'),
    ])

    expect(createChat).not.toHaveBeenCalled()
    expect(listGlobalProviders).toHaveBeenCalledOnce()
    expect(toastError).toHaveBeenCalledExactlyOnceWith(said, expect.any(String))
  })

  it('names the host by its name, never its id, also when it was removed while being asked', async () => {
    resetHostWorld()
    pairRemoteHost('host-1', 'Studio Mac')
    loadProjects(projectOn('p-remote', 'host-1'))
    useAgentProvidersStore.setState({ remote: {} })
    let fail!: (reason: Error) => void
    listGlobalProviders.mockReturnValueOnce(new Promise((_, reject) => (fail = reject)))

    const click = handleCreateHomeThread('p-remote', 'home-remote')
    act(() => useHostConfigStore.getState().removeHost('host-1'))
    fail(new Error('gone'))
    await click

    expect(toastError).toHaveBeenCalledExactlyOnceWith(
      'Couldn’t reach Studio Mac',
      expect.any(String),
    )
  })

  it.each([
    [
      'sends an unconfigured host’s project to Hosts',
      () => loadProjects(projectOn('p', 'host-2')),
      /^This project’s host is not available \| .*Hosts/,
    ],
    [
      'says a loading list is loading',
      () => resetHostWorld(),
      /^Still loading your projects \| (?!.*Hosts)/,
    ],
  ])('%s, never a retry', async (_, arrange, said) => {
    arrange()
    pairRemoteHost('host-1')

    await handleCreateHomeThread('p', 'home')

    expect(createChat).not.toHaveBeenCalled()
    expect(toastError).toHaveBeenCalledOnce()
    expect(toastError.mock.calls[0]?.join(' | ')).toMatch(said)
  })
})

describe('the draft a new thread composer opens on', () => {
  const terminalless = () =>
    useSettingsStore.setState((state) => ({
      settings: { ...state.settings, chatIsDefaultPresentation: true },
    }))
  const shownDraft = () => windowPaneStore.getState().panes[draftPaneId() ?? '']?.chatId ?? ''
  const opened = async () => {
    await openThreadDraft('p1', 'home-ws-1', vi.fn())
    return shownDraft()
  }
  const leave = () =>
    windowPaneStore.getState().paneActions.retargetPane(draftPaneId() ?? '', 'other', null)

  it('is the unsent one of the same folder once no composer shows it', async () => {
    terminalless()
    const first = await opened()
    leave()
    expect(await opened()).toBe(first)
  })

  it('lets the footer open its list by itself again for each newly opened composer', async () => {
    terminalless()
    const first = await opened()
    expect(claimAutoOpen(first)).toBe(true)
    leave()
    expect(claimAutoOpen(await opened())).toBe(true)
  })

  it('is a fresh one while the create from it is still pending', async () => {
    terminalless()
    const first = await opened()
    leave()
    useDraftSendingStore.setState({ [first]: true })
    expect(await opened()).not.toBe(first)
  })
})
