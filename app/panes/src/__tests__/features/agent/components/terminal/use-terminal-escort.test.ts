import { act, fireEvent, renderHook, screen, waitFor } from '@testing-library/react'
import { createElement } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/components/use-terminal-escort.test.ts
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import * as readsApi from '@/features/agent/api/chat/agent-chat-reads'
import { applyEntityFrame } from '@/core/entities/entity/entity-store'
=======
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import * as readsApi from '@/features/agent/api/chat/agent-chat-reads'
import { applyEntityFrame } from '@/core/entities/entity/entity-store'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/components/terminal/use-terminal-escort.test.ts
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import * as lazyTerminalMod from '@/features/terminal/components/view/lazy-xterm-terminal'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { chatPane, renderChatPane, stubPaneChrome } from '@/__tests__/__fixtures__/agent-pane'
import * as commandsApi from '@/features/agent/api/chat/agent-chat-commands'
import { useTerminalEscort } from '@/features/agent/components/terminal/use-terminal-escort'
import {
  presetChatLandingPresentation,
  useChatPresentation,
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { chatStore } from '@/features/agent/stores/chat-store'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { useSettingsStore } from '@/features/settings/store'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import {
  chatSnapshot,
  nextVersion,
  provider,
  resetChatStore,
  seedChats,
  setChatTerminalWait,
  setProviders,
  writeChat,
} from '@/__tests__/__fixtures__/agent-chat'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/bridge/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/bridge/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const toTerminal = vi.spyOn(commandsApi, 'switchToTerminal')
const toNative = vi.spyOn(commandsApi, 'switchToNative')
const records: string[] = []

interface Props {
  recorded: LandingChatPresentation | null
  waiting?: boolean
  dormant?: boolean
}

const startSession = vi.fn(() => records.push('start'))

function useEscortPane({ recorded, waiting = false, dormant = false }: Props) {
  const view = useChatPresentation('c1', { current: null }, null, recorded)
  const escort = useTerminalEscort({
    wsId: 'w1',
    chatId: 'c1',
    providers: [provider('claude', 'Claude')],
    activeProviderId: 'claude',
    onTerminalSurface: false,
    recordedSurface: recorded,
    waiting,
    isVisible: true,
    presentation: view.presentation,
    setPresentation: view.setPresentation,
    splitting: view.splitting,
    setSplitFocus: view.setSplitFocus,
    setReturnOffered: view.setReturnOffered,
    terminalApiRef: { current: null },
    dormant,
    offline: false,
    startSession,
  })
  return { ...view, ...escort }
}

const renderPane = (initial: Props) => renderHook(useEscortPane, { initialProps: initial })

const preferring = (landing: LandingChatPresentation) =>
  useSettingsStore.setState({
    settings: {
      ...getDefaultSettingsSnapshot(),
      chatIsDefaultPresentation: landing === 'chat',
      chatSplitPresentationEnabled: true,
    },
  })

beforeEach(() => {
  records.length = 0
  startSession.mockClear()
  toTerminal.mockReset().mockImplementation(() => {
    records.push('terminal')
    return Promise.resolve('pty-1')
  })
  toNative.mockReset().mockImplementation(() => {
    records.push('chat')
    return Promise.resolve()
  })
  setActiveWorkspaceId('w1')
  preferring('chat')
})

afterEach(() => {
  platform.mobile = false
  chatStore.setState({ presentations: {} })
})

describe('useTerminalEscort — a hot-swap chat records every surface it is shown on', () => {
  it('records each tab switch, terminal to chat to terminal, and split as the chat', () => {
    const { result } = renderPane({ recorded: 'chat' })

    act(() => result.current.chooseSurface('terminal'))
    act(() => result.current.chooseSurface('chat'))
    act(() => result.current.chooseSurface('terminal'))
    act(() => result.current.chooseSurface('split'))

    expect(result.current.presentation).toBe('split')
    expect(records).toEqual(['terminal', 'chat', 'terminal', 'chat'])
  })

  it('neither moves nor records a surface when the CLI starts or stops waiting', () => {
    const { result, rerender } = renderPane({ recorded: 'chat' })

    rerender({ recorded: 'chat', waiting: true })
    expect(result.current.presentation).toBe('chat')
    rerender({ recorded: 'chat', waiting: false })

    expect(result.current.presentation).toBe('chat')
    expect(records).toEqual([])
  })

  it.each(['chat', 'terminal'] as const)(
    'lands a reload on the recorded %s over the preference, recording nothing',
    (recorded) => {
      preferring(recorded === 'chat' ? 'terminal' : 'chat')
      const { result, rerender } = renderPane({ recorded: null })

      rerender({ recorded })

      expect(result.current.presentation).toBe(recorded)
      expect(records).toEqual([])
    },
  )
})

describe('useTerminalEscort — on the phone, which shows only the chat', () => {
  beforeEach(() => {
    platform.mobile = true
  })

  it('brings a chat recorded on its TUI back to the chat once its record lands', () => {
    const { rerender } = renderPane({ recorded: null })
    expect(records).toEqual([])

    rerender({ recorded: 'terminal' })

    expect(records).toEqual(['chat'])
  })

  it('keeps a chat the user opened on its terminal there when its record lands', () => {
    presetChatLandingPresentation('c1', 'terminal')
    const { result, rerender } = renderPane({ recorded: null })
    rerender({ recorded: 'terminal' })
    expect([result.current.presentation, records]).toEqual(['terminal', []])
  })

  it('records nothing for a chat already on the chat, nor when another device moves it later', () => {
    const { rerender } = renderPane({ recorded: 'chat' })

    rerender({ recorded: 'terminal' })

    expect(records).toEqual([])
  })
})

describe('useTerminalEscort — opening the terminal of a chat whose CLI is gone', () => {
  it('starts the CLI once the terminal is the recorded surface', async () => {
    const { result } = renderPane({ recorded: 'chat', dormant: true })

    await act(async () => result.current.openTerminal())

    expect(result.current.presentation).toBe('terminal')
    expect(records).toEqual(['terminal', 'start'])
  })

  it('starts nothing for a chat whose CLI still runs', async () => {
    const { result } = renderPane({ recorded: 'chat' })

    await act(async () => result.current.openTerminal())

    expect(result.current.presentation).toBe('terminal')
    expect(startSession).not.toHaveBeenCalled()
  })
})

stubPaneChrome()
vi.spyOn(readsApi, 'getSlashCatalog').mockResolvedValue({
  providerId: 'claude',
  completeness: 'model_visible',
  items: [],
  warnings: [],
})
vi.spyOn(lazyTerminalMod, 'LazyXtermTerminal').mockImplementation(
  ({ sessionId, isVisible }: { sessionId: string; isVisible?: boolean }) =>
    createElement('div', {
      'data-testid': 'xterm',
      'data-session-id': sessionId,
      'data-visible': String(isVisible),
    }),
)

describe('useTerminalEscort — as the chat pane drives it', () => {
  beforeEach(() => {
    resetChatStore()
    toTerminal.mockImplementation(async () => {
      writeChat({ id: 'c1', surface: 'terminal', terminalSessionId: 'term-session-1' })
      return 'term-session-1'
    })
    toNative.mockImplementation(async () => writeChat({ id: 'c1', surface: undefined }))
    useTerminalStore.setState({ sessions: new Map() })
    localStorage.clear()
  })

  const waitProviders = [provider('claude', 'Claude')]

  function liveChat(wait?: { kind: string }): AgentChat {
    return chatSnapshot({
      id: 'c1',
      title: 'Chat c1',
      liveRunnerId: 'r1',
      terminalSessionId: 'pty-1',
      activeProviderId: 'claude',
      phase: 'dormant',
      terminalWait: wait,
    })
  }

  function seedOne(list: AgentProvider[], chat: AgentChat) {
    setProviders(list)
    seedChats([chat])
    return createWorkspaceStore('w1')
  }
  const seed = (wait?: { kind: string }) => seedOne(waitProviders, liveChat(wait))

  const nonHotswapProviders = [provider('codex', 'Codex', { hotswap: false })]

  const nonHotswapChat = (wait?: { kind: string }): AgentChat => ({
    ...liveChat(wait),
    terminalSessionId: '',
    activeProviderId: 'codex',
  })

  const seedNonHotswap = (wait?: { kind: string }) =>
    seedOne(nonHotswapProviders, nonHotswapChat(wait))

  const renderSurface = renderChatPane

  async function renderLeft(store: ReturnType<typeof seed>) {
    const view = await renderSurface(store)
    await act(async () => view.rerender(chatPane(store, { isVisible: false })))
  }

  async function setWait(wait: { kind: string } | null) {
    await act(async () => {
      setChatTerminalWait('c1', wait)
    })
  }

  const showing = () =>
    (screen.getByTestId('agent-chat-surface').dataset.presented === 'false'
      ? 'terminal'
      : 'chat') as 'chat' | 'terminal'

  const STREAMED_CHAT = {
    id: 'c1',
    spaceId: 'w1',
    title: 'Chat c1',
    liveRunnerId: 'r1',
    terminalSessionId: 'pty-1',
    activeProviderId: 'claude',
    working: true,
    terminalWait: { kind: 'workspace_trust' },
    createdAt: '2026-01-01T00:00:00Z',
    version: 1,
    phase: 'live',
  }

  const streamChat = (data: typeof STREAMED_CHAT) =>
    act(async () =>
      applyEntityFrame('local', {
        t: 'entity',
        scope: 'chat:c1',
        kind: 'chat',
        id: 'c1',
        v: nextVersion(),
        data,
      }),
    )

  const surfaceToggle = () => screen.getByRole('tab', { name: 'Terminal' })

  describe('AgentChatPane — waiting in the terminal', () => {
    it.each([
      {
        name: 'says what the agent is waiting on',
        wait: { kind: 'workspace_trust' },
        said: 'Claude is asking whether you trust this folder',
      },
      {
        name: 'reports an unidentified prompt without naming it',
        wait: { kind: '' },
        said: 'Claude is waiting for input in its terminal',
      },
    ])('$name and leaves the surface to the user', async ({ wait, said }) => {
      const store = seed()
      await renderSurface(store)
      expect(showing()).toBe('chat')

      await setWait(wait)

      expect(screen.getByTestId('agent-terminal-wait')).toHaveTextContent(said)
      expect(screen.getByRole('button', { name: 'Open Terminal' })).toBeInTheDocument()
      expect(showing()).toBe('chat')
    })

    it('shows the banner from the live state frame the engine streams on the chat scope', async () => {
      const store = seed()
      await renderSurface(store)

      await streamChat(STREAMED_CHAT)

      expect(screen.getByTestId('agent-terminal-wait')).toHaveTextContent(
        'Claude is asking whether you trust this folder',
      )
    })

    it('keeps a chat that is already waiting on the chat, and there once the wait clears', async () => {
      const store = seed({ kind: 'workspace_trust' })
      await renderSurface(store)
      expect(showing()).toBe('chat')

      await setWait(null)

      expect(showing()).toBe('chat')
      expect(screen.queryByTestId('agent-return-to-chat')).not.toBeInTheDocument()
    })

    it('opens a hidden tab’s chat only once it is shown, and keeps it after', async () => {
      const store = seed()
      const view = await renderSurface(store, { isVisible: false })
      expect(chatStore.getState().feeds.c1).toBeUndefined()
      await act(async () => view.rerender(chatPane(store)))
      expect(chatStore.getState().feeds.c1).toBeDefined()
      await act(async () => view.rerender(chatPane(store, { isVisible: false })))
      expect(chatStore.getState().feeds.c1).toBeDefined()
    })

    it('takes the user back when they accept the offer', async () => {
      const store = seed()
      await renderSurface(store)
      await setWait({ kind: 'workspace_trust' })
      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))
      await setWait(null)

      fireEvent.click(screen.getByRole('button', { name: 'Return to Chat' }))

      expect(showing()).toBe('chat')
      expect(screen.queryByTestId('agent-return-to-chat')).not.toBeInTheDocument()
    })

    it('stops offering when the user dismisses it', async () => {
      const store = seed()
      await renderSurface(store)
      await setWait({ kind: 'workspace_trust' })
      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))
      await setWait(null)

      fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }))

      expect(showing()).toBe('terminal')
      expect(screen.queryByTestId('agent-return-to-chat')).not.toBeInTheDocument()
    })

    it('never moves a user it did not move itself', async () => {
      const store = seed()
      await renderSurface(store)
      fireEvent.click(surfaceToggle())
      expect(showing()).toBe('terminal')

      await setWait({ kind: 'workspace_trust' })
      await setWait(null)

      expect(showing()).toBe('terminal')
      expect(screen.queryByTestId('agent-return-to-chat')).not.toBeInTheDocument()
    })

    it('offers the way back to a user who followed the banner', async () => {
      const store = seed()
      await renderLeft(store)
      await setWait({ kind: 'workspace_trust' })
      expect(showing()).toBe('chat')

      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))
      expect(showing()).toBe('terminal')
      await setWait(null)

      expect(showing()).toBe('terminal')
      expect(screen.getByTestId('agent-return-to-chat')).toBeInTheDocument()
    })

    it('renders the wait banner inside AgentEmptyDocument, not as a free-floating row above it', async () => {
      const store = seed()
      await renderSurface(store)
      await setWait({ kind: 'workspace_trust' })

      const banner = screen.getByTestId('agent-terminal-wait')
      const handle = banner.closest('.dochandle')
      expect(handle).not.toBeNull()
      expect(banner.closest('.banner')).not.toBeNull()
      expect(handle?.closest('.docwrap')).not.toBeNull()
    })

    it('clears the overlay header row when one floats above this pane', async () => {
      const store = seed()
      await renderSurface(store, { belowOverlayHeader: true })
      await setWait({ kind: 'workspace_trust' })

      screen.getByTestId('agent-terminal-wait')
      const section = document.querySelector('.agent-chat.chat') as HTMLElement
      expect(section.style.getPropertyValue('--agent-header-clearance')).toBe('50px')
    })

    it('keeps its original offset with no overlay header above (default)', async () => {
      const store = seed()
      await renderSurface(store)
      await setWait({ kind: 'workspace_trust' })

      screen.getByTestId('agent-terminal-wait')
      const section = document.querySelector('.agent-chat.chat') as HTMLElement
      expect(section.style.getPropertyValue('--agent-header-clearance')).toBe('8px')
    })

    it('keeps the chat surface hidden after Open Terminal, even while still waiting', async () => {
      const store = seed()
      await renderLeft(store)
      await setWait({ kind: 'workspace_trust' })
      expect(showing()).toBe('chat')

      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))
      expect(showing()).toBe('terminal')

      const chatSurface = screen.getByTestId('agent-chat-surface')
      expect(chatSurface.dataset.presented).toBe('false')
    })

    it('does nothing at all to a chat that is not waiting', async () => {
      const store = seed()

      await renderSurface(store)

      expect(showing()).toBe('chat')
      expect(screen.queryByTestId('agent-terminal-wait')).not.toBeInTheDocument()
      expect(screen.queryByTestId('agent-return-to-chat')).not.toBeInTheDocument()
    })
  })

  describe('AgentChatPane — waiting in the terminal (non-hotswap provider)', () => {
    it("calls switchToTerminal when the wait banner's Open Terminal button is used", async () => {
      const store = seedNonHotswap()
      await renderLeft(store)
      await setWait({ kind: 'workspace_trust' })
      expect(showing()).toBe('chat')

      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))

      await waitFor(() => expect(showing()).toBe('terminal'))
      expect(toTerminal).toHaveBeenCalledWith('w1', 'c1')
    })

    it('hands the chat back to its api channel when the user returns after the prompt', async () => {
      const store = seedNonHotswap()
      await renderSurface(store)
      await setWait({ kind: 'workspace_trust' })
      expect(toTerminal).not.toHaveBeenCalled()
      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))
      await waitFor(() => expect(showing()).toBe('terminal'))

      await setWait(null)
      fireEvent.click(screen.getByRole('button', { name: 'Return to Chat' }))

      await waitFor(() => expect(showing()).toBe('chat'))
      expect(toNative).toHaveBeenCalledWith('w1', 'c1')
    })

    it('leaves the user on chat when switchToTerminal is refused', async () => {
      toTerminal.mockRejectedValue(new Error('agent: provider cannot hand a live turn'))
      const store = seedNonHotswap()
      await renderSurface(store)
      await setWait({ kind: 'workspace_trust' })

      fireEvent.click(screen.getByRole('button', { name: 'Open Terminal' }))
      await waitFor(() => expect(toTerminal).toHaveBeenCalledWith('w1', 'c1'))

      expect(showing()).toBe('chat')
    })
  })

  describe('AgentChatPane — a non-hotswap chat after a reload', () => {
    const landOn = (presentation: 'chat' | 'terminal') =>
      useSettingsStore.setState({
        settings: {
          ...getDefaultSettingsSnapshot(),
          chatIsDefaultPresentation: presentation === 'chat',
        },
      })

    it('opens on the chat its daemon holds, even where new chats land on the terminal', async () => {
      landOn('terminal')
      const store = seedNonHotswap()
      await renderSurface(store)

      expect(showing()).toBe('chat')
      expect(toTerminal).not.toHaveBeenCalled()
      expect(toNative).not.toHaveBeenCalled()
    })

    it('opens on the terminal view its daemon holds, even where new chats land on the chat', async () => {
      landOn('chat')
      const store = seedOne(nonHotswapProviders, {
        ...nonHotswapChat(),
        terminalSessionId: 'pty-1',
        surface: 'terminal',
      })
      await renderSurface(store)

      expect(showing()).toBe('terminal')
      expect(toTerminal).not.toHaveBeenCalled()
      expect(toNative).not.toHaveBeenCalled()
    })
  })
})
