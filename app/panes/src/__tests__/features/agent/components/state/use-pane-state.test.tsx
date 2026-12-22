import { act, fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { provider, seedChats } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  dormantChat,
  liveChat,
  openChatPane,
  renderPane,
  resumeChatFn,
  seedWorkspace,
  submitPromptFn,
  toastErrorFn,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'
import { seedFeed, spokenIn } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { streamDaemonFor } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import * as providersApi from '@/features/agent/api/provider/agent-providers-api'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

vi.mock(
  '@/lib/shell/platform',
  async () => (await import('@/__tests__/__fixtures__/panes/pane-platform')).platformModule,
)

describe('usePaneState', () => {
  it.each([
    {
      title: 'attaches the runner terminal of a live chat',
      chats: [liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })],
      session: 'pty1',
    },
    {
      title: 'follows its runner to the chat that now runs it',
      chats: [dormantChat({ id: 'c1' }), liveChat({ id: 'c2', runnerId: 'r1', pty: 'pty2' })],
      session: 'pty2',
    },
    {
      title: 'attaches nothing for a dormant chat',
      chats: [dormantChat({ id: 'c1' })],
      session: null,
    },
  ])('$title', async ({ chats, session }) => {
    const store = seedWorkspace(chats)
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    const terminal = screen.queryByTestId('xterm')
    expect(terminal?.getAttribute('data-session-id') ?? null).toBe(session)
  })

  it('moves the terminal onto a new session when the chat list changes', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    await act(async () => {
      seedChats([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty9' })])
    })
    expect(screen.getByTestId('xterm')).toHaveAttribute('data-session-id', 'pty9')
  })
})

const listProvidersFn = vi.spyOn(providersApi, 'listProviders')
const listGlobalProvidersFn = vi.spyOn(providersApi, 'listGlobalProviders')

const providers: AgentProvider[] = [
  provider('claude', 'Claude', { modelSelect: true, models: ['opus', 'sonnet'] }),
  provider('codex', 'Codex', { modelSelect: true, models: ['gpt-5'] }),
]

const chatOn = (id: string, providerId: string) => dormantChat({ id, provider: providerId })

function unmountedWorkspace(chats: AgentChat[], wsId = 'w1') {
  const store = createWorkspaceStore(wsId)
  seedChats(chats)
  return store
}

const flush = () => act(() => Promise.resolve())

async function settle(rounds = 12) {
  for (let index = 0; index < rounds; index++) await flush()
}

beforeEach(() => {
  listProvidersFn.mockReset()
  listGlobalProvidersFn.mockReset().mockResolvedValue(providers)
  for (const id of ['c1', 'c2', 'c3']) seedFeed(id, spokenIn(id))
  useAgentProvidersStore.setState({ providers: [], status: 'idle', remote: {} })
})

describe('reopening an already-run conversation', () => {
  it.each([
    { name: 'names its provider when only the GLOBAL catalogue is loaded', preloaded: true },
    { name: 'loads the catalogue itself when no copy is populated yet', preloaded: false },
  ])('$name', async ({ preloaded }) => {
    if (preloaded) useAgentProvidersStore.getState().setProviders(providers)
    const store = unmountedWorkspace([chatOn('c1', 'claude')])

    await renderPane(store, openChatPane(store, 'c1', ''))
    await settle()

    const picker = screen.queryByTestId('agent-selection-picker')
    expect(
      picker,
      'the provider control must exist — a chat that ran under a provider can always name it',
    ).not.toBeNull()
    expect(picker?.getAttribute('aria-label')).toContain('Claude')
    if (!preloaded) expect(listGlobalProvidersFn).toHaveBeenCalledWith()
  })
})

describe('a chat that records no agent', () => {
  async function openUnassigned(list: AgentProvider[]) {
    useAgentProvidersStore.getState().setProviders(list)
    listGlobalProvidersFn.mockResolvedValue(list)
    const store = unmountedWorkspace([chatOn('c3', '')])
    await renderPane(store, openChatPane(store, 'c3', ''))
    await settle()
  }

  it('says no agent is installed, and a send reaches neither the daemon nor a toast', async () => {
    await openUnassigned(providers.map((p) => ({ ...p, connected: false })))

    expect(screen.getByTestId('agent-session-note')).toHaveTextContent(
      'No agent is installed. Add one in Settings → Agents to start this chat.',
    )
    const input = screen.getByRole('textbox', { name: /message the agent/i })
    fireEvent.change(input, { target: { value: 'hello' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    await settle()

    expect(submitPromptFn).not.toHaveBeenCalled()
    expect(resumeChatFn).not.toHaveBeenCalled()
    expect(toastErrorFn).not.toHaveBeenCalled()
    expect(screen.queryByTestId('pane-resume')).toBeNull()
  })

  it('asks for a pick when an agent is installed', async () => {
    await openUnassigned(providers)

    expect(screen.getByTestId('agent-session-note')).toHaveTextContent(
      'This chat has no agent yet. Pick one, then send a message to start it.',
    )
    expect(screen.getByTestId('agent-selection-picker')).toBeInTheDocument()
  })
})

describe('a pane on a remote host', () => {
  const codex = providers.filter((p) => p.id === 'codex')

  beforeEach(() => {
    resetHostWorld()
    pairRemoteHost('host-1')
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
    recordWorkspaceScope({ projectId: 'p-remote', repoId: 'r', wsId: 'w-remote' })
    loadProjects(projectOn('p-remote', 'host-1'))
    useAgentProvidersStore.getState().setProviders(providers)
  })
  afterEach(() => resetHostWorld())

  it('asks that host for its list rather than offering the local one', async () => {
    const chat = { ...chatOn('c9', 'codex'), workspaceId: 'w-remote' }
    const store = unmountedWorkspace([chat], 'w-remote')
    seedFeed('c9', spokenIn('c9'))
    let answer!: (list: AgentProvider[]) => void
    listGlobalProvidersFn.mockReturnValue(new Promise<AgentProvider[]>((r) => (answer = r)))

    await renderPane(store, openChatPane(store, 'c9', '', 'Chat', 'w-remote'))
    await settle()
    expect(listGlobalProvidersFn).not.toHaveBeenCalled()

    await act(async () => streamDaemonFor('host-1').deliver({ t: 'synced', scope: 'projects' }))
    await settle()

    expect(listGlobalProvidersFn).toHaveBeenCalledExactlyOnceWith('host-1')
    expect(listProvidersFn).not.toHaveBeenCalled()
    expect(screen.queryByTestId('agent-selection-picker')).toBeNull()

    await act(async () => answer(codex))
    await settle()

    const picker = screen.getByTestId('agent-selection-picker')
    expect(picker.getAttribute('aria-label')).toContain('Codex')
    expect(useAgentProvidersStore.getState().providers).toEqual(providers)
  })
})

it('names the incoming provider’s model after a switch, never the outgoing one’s', async () => {
  useAgentProvidersStore.getState().setProviders(providers)
  const on = (provider: string, model: string) => ({ ...chatOn('c1', provider), model })
  const store = unmountedWorkspace([on('claude', 'sonnet')])
  await renderPane(store, openChatPane(store, 'c1', ''))
  await settle()
  const chip = () => screen.getByTestId('agent-selection-picker').getAttribute('aria-label')
  expect(chip()).toContain('Claude, model sonnet')
  await act(async () => seedChats([on('codex', 'sonnet')]))
  expect(chip()).toContain('Codex, model Model')
  await act(async () => seedChats([on('codex', 'gpt-5')]))
  expect(chip()).toContain('Codex, model gpt-5')
})
