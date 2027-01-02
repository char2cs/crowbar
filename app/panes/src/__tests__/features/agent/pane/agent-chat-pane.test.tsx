import { createElement } from 'react'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { heldScopes } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { wsManager } from '@/core/stream/ws-manager'
import { AgentChatPaneGate as AgentChatPane } from '@/features/agent/pane/agent-chat-pane-gate'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'
import {
  seedChats,
  setChatTerminalWait,
  setChatWorking,
  setProviders,
  writeChat,
} from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  dormantChat,
  landOnTerminal,
  liveChat,
  liveChatNoTerminal,
  openChatPane,
  paneOf,
  type Store,
  providers,
  renderPane,
  resumeChatFn,
  seedWorkspace,
  startingChat,
  submitPromptFn,
  switchProviderFn,
  switchToNativeFn,
  switchToTerminalFn,
  toastErrorFn,
  typeAndSend,
  unseededWorkspace,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'
import { ApiError } from '@/lib/errors/problem/api-error'
import { chatStore } from '@/features/agent/stores/chat-store'
import { ledger, seedFeed, spokenIn } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { deferred } from '@/__tests__/__fixtures__/deferred'

const mountGate = (
  store: Store,
  paneId: string,
  flags: { isActivePane: boolean; isVisible: boolean; belowOverlayHeader?: boolean },
) => {
  const { chatId, runnerId } = paneOf(store, paneId)
  const props = { chatId: chatId ?? '', runnerId: runnerId ?? '', wsId: 'w1', paneId, ...flags }
  const gate = createElement(AgentChatPane, props)
  return act(() => render(createElement(WorkspaceStoreContext.Provider, { value: store }, gate)))
}

describe('AgentChatPane', () => {
  it('accepts a prompt while the runner is spawning', async () => {
    const store = seedWorkspace([startingChat({ id: 'c1' })])
    seedFeed('c1', spokenIn('c1'))
    await renderPane(store, openChatPane(store, 'c1', ''))

    typeAndSend('while it starts')

    await vi.waitFor(() => expect(submitPromptFn).toHaveBeenCalledTimes(1))
    expect(submitPromptFn.mock.calls[0]?.[0].text).toBe('while it starts')
  })

  it('never revives from the pending state, before the chat list has landed', async () => {
    const store = seedWorkspace([])
    await renderPane(store, openChatPane(store, 'c1', 'r1'))

    expect(resumeChatFn).not.toHaveBeenCalled()
    expect(screen.queryByText(/resuming this chat/i)).not.toBeInTheDocument()

    await act(async () => {
      seedChats([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    })
    expect(resumeChatFn).not.toHaveBeenCalled()
    expect(await screen.findByTestId('xterm')).toHaveAttribute('data-session-id', 'pty1')
  })

  it.each([{ view: 'chat' }, { view: 'terminal' }])(
    'does not revive a live runner with no terminal to attach, in the $view view',
    async ({ view }) => {
      if (view === 'terminal') landOnTerminal()
      const store = seedWorkspace([liveChatNoTerminal({ id: 'c1', runnerId: 'r1' })])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      expect(resumeChatFn).not.toHaveBeenCalled()
      expect(screen.queryByTestId('pane-resume')).not.toBeInTheDocument()
      expect(screen.queryByText(/could not restart this agent/i)).not.toBeInTheDocument()
      expect(screen.queryByTestId('xterm')).toBeNull()
      expect(screen.queryByText(/no terminal view attached/i) !== null).toBe(view === 'terminal')
    },
  )

  it('does not revive a hidden dormant chat', async () => {
    const store = seedWorkspace([dormantChat({ id: 'c1' })])
    const paneId = openChatPane(store, 'c1', '')
    await mountGate(store, paneId, { isActivePane: true, isVisible: false })

    expect(resumeChatFn).not.toHaveBeenCalled()
    expect(screen.queryByText(/resuming this chat/i)).not.toBeInTheDocument()
    expect(screen.queryByTestId('xterm')).toBeNull()
  })

  it('never resumes a dormant chat on open, and still takes a message', async () => {
    const store = seedWorkspace([dormantChat({ id: 'c1' })])
    await renderPane(store, openChatPane(store, 'c1', ''))

    expect(resumeChatFn).not.toHaveBeenCalled()
    expect(screen.queryByTestId('agent-session-note')).toBeNull()
    typeAndSend('wake up')
    await waitFor(() => expect(submitPromptFn).toHaveBeenCalledTimes(1))
    expect(resumeChatFn).not.toHaveBeenCalled()
  })

  it.each(['stopped', 'retracted', 'resume_failed', 'daemon_restart'])(
    'says nothing about the last exit (%s): the next message continues',
    async (reason) => {
      const exited = ledger('c1', 4).row('runner_exited', { runnerId: 'r1', reason, exitCode: 0 })
      seedFeed('c1', [...spokenIn('c1'), exited])
      const store = seedWorkspace([dormantChat({ id: 'c1' })])
      await renderPane(store, openChatPane(store, 'c1', ''))
      expect(screen.queryByTestId('agent-session-note')).toBeNull()
      expect(screen.queryByText(/Send a message to/)).toBeNull()
    },
  )

  it.each([
    { title: 'starts a session from the terminal surface only when asked', failure: null },
    {
      title: 'toasts when starting a session fails',
      failure: new ApiError('terminal: command not found: provider-b', 424),
    },
  ])('$title', async ({ failure }) => {
    landOnTerminal()
    if (failure) resumeChatFn.mockRejectedValue(failure)
    const store = seedWorkspace([dormantChat({ id: 'c1' })])
    await renderPane(store, openChatPane(store, 'c1', ''))

    expect(resumeChatFn).not.toHaveBeenCalled()
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /start session/i }))
    })
    expect(resumeChatFn).toHaveBeenCalledWith('w1', 'c1')
    expect(toastErrorFn).toHaveBeenCalledTimes(failure ? 1 : 0)
  })

  describe('header clearance under an overlay chat-blur header', () => {
    const section = () => document.querySelector('.agent-chat.chat') as HTMLElement

    it.each([
      {
        title: 'the reviving signpost',
        chat: startingChat({ id: 'c1' }),
        runnerId: '',
        awaited: 'agent-reviving-banner',
        property: '--agent-header-clearance',
        overlay: true,
        clearance: '50px',
      },
      {
        title: 'the attached chat once no banner covers it',
        chat: liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' }),
        runnerId: 'r1',
        awaited: 'agent-empty-document',
        property: '--agent-header-clearance',
        overlay: true,
        clearance: '50px',
      },
      {
        title: 'the transcript, with the full dissolve zone rather than the banner click-target',
        chat: liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' }),
        runnerId: 'r1',
        awaited: 'agent-empty-document',
        property: '--agent-transcript-header-clearance',
        overlay: true,
        clearance: '98px',
      },
      {
        title: 'the transcript with no overlay header above',
        chat: liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' }),
        runnerId: 'r1',
        awaited: 'agent-empty-document',
        property: '--agent-transcript-header-clearance',
        overlay: false,
        clearance: '0px',
      },
    ])('clears $title', async ({ chat, runnerId, awaited, property, overlay, clearance }) => {
      chatStore.setState({ feeds: {} })
      const store = seedWorkspace([chat])
      await mountGate(store, openChatPane(store, 'c1', runnerId), {
        isActivePane: true,
        isVisible: true,
        belowOverlayHeader: overlay,
      })

      await screen.findByTestId(awaited)
      expect(section().style.getPropertyValue(property)).toBe(clearance)
    })

    it.each([
      ['an overlay header above', true, '42px'],
      ['no overlay header', false, '0px'],
    ])('starts the terminal surface below the header row with %s', async (_, overlay, inset) => {
      landOnTerminal()
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      await mountGate(store, openChatPane(store, 'c1', 'r1'), {
        isActivePane: true,
        isVisible: true,
        belowOverlayHeader: overlay,
      })

      const surface = await screen.findByTestId('agent-terminal-surface')
      expect(surface.style.paddingTop).toBe(inset)
    })
  })
  it('drops the left-only chat gutter for fingers', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)
    expect(document.querySelector('.agent-chat-pane')).not.toHaveAttribute('data-touch')
    cleanup()

    setDevice('phone')
    await renderPane(store, paneId)
    expect(document.querySelector('.agent-chat-pane')).toHaveAttribute('data-touch')
  })

  it('follows its runner to a new chat without remounting the terminal', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)

    const term = await screen.findByTestId('xterm')
    expect(term).toHaveAttribute('data-session-id', 'pty1')

    await act(async () => {
      seedChats([
        dormantChat({ id: 'c1' }),
        liveChat({ id: 'c2', runnerId: 'r1', pty: 'pty1', title: 'Fresh' }),
      ])
    })

    expect(paneOf(store, paneId)).toMatchObject({ chatId: 'c1', runnerId: 'r1' })
    expect(await screen.findByTestId('xterm')).toBe(term)
    await act(async () => {
      windowPaneStore.getState().paneActions.retargetPane(paneId, 'c2', 'r1')
    })
    expect(paneOf(store, paneId)).toMatchObject({ chatId: 'c2', runnerId: 'r1' })
    expect(await screen.findByTestId('xterm')).toBe(term)
    expect(screen.queryByText(/this agent has exited/i)).not.toBeInTheDocument()
  })

  it('does not show the exited state when the runner merely moved', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)

    await act(async () => {
      seedChats([dormantChat({ id: 'c1' }), liveChat({ id: 'c2', runnerId: 'r1', pty: 'pty1' })])
    })

    expect(screen.queryByText(/this agent has exited/i)).not.toBeInTheDocument()
    expect(screen.queryByTestId('pane-resume')).not.toBeInTheDocument()
    expect(resumeChatFn).not.toHaveBeenCalled()
    expect(screen.getByTestId('xterm')).toBeTruthy()
  })

  it('attaches the live runner PTY: mounts an attach-only terminal onto it', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)

    const xterm = await screen.findByTestId('xterm')
    expect(xterm.getAttribute('data-session-id')).toBe('pty1')
    expect(xterm.getAttribute('data-active')).toBe('false')
    expect(xterm.getAttribute('data-visible')).toBe('false')
    expect(xterm.getAttribute('data-attach-only')).toBe('true')
  })

  it('renders nothing (not the exited state) while the chat list is still loading', async () => {
    const store = unseededWorkspace()
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)

    expect(screen.queryByTestId('xterm')).toBeNull()
    expect(screen.queryByTestId('pane-resume')).not.toBeInTheDocument()
    expect(screen.queryByText(/this agent has exited/i)).not.toBeInTheDocument()
  })

  it('reads a restored chat before the chat list lands, when its pane records the workspace', async () => {
    const store = unseededWorkspace()
    const paneId = openChatPane(store, 'c1', 'r1')
    windowPaneStore.setState((s) => {
      s.panes[paneId].workspaceId = 'w1'
      return s
    })
    await renderPane(store, paneId)

    expect(heldScopes('chat:')).toContain('chat:c1')
  })

  it('views a chat through its stream scope alone', async () => {
    const subscribe = vi.spyOn(wsManager, 'subscribe')
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    expect(heldScopes('chat:')).toContain('chat:c1')
    expect(subscribe.mock.calls.flat().join(' ')).not.toMatch(/\/attach\b/)
    subscribe.mockRestore()
  })

  it('opens the feed of a chat with no recorded workspace before the list lands', async () => {
    const store = unseededWorkspace()
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)

    expect(heldScopes('chat:')).toContain('chat:c1')
  })

  it.each([{ isVisible: true }, { isVisible: false }])(
    'keeps an inactive, attached chat mounted with its terminal inactive and hidden (visible: $isVisible)',
    async ({ isVisible }) => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      const paneId = openChatPane(store, 'c1', 'r1')
      await mountGate(store, paneId, { isActivePane: false, isVisible })

      const xterm = await screen.findByTestId('xterm')
      expect(xterm).toHaveAttribute('data-session-id', 'pty1')
      expect(xterm.getAttribute('data-active')).toBe('false')
      expect(xterm.getAttribute('data-visible')).toBe('false')
      expect(resumeChatFn).not.toHaveBeenCalled()
    },
  )

  it('adopts the chat new runner in place — new PTY, but the SAME terminal (no remount)', async () => {
    landOnTerminal()
    const store = seedWorkspace([
      liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1', provider: 'provider-b' }),
    ])
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)

    const before = await screen.findByTestId('xterm')
    expect(before).toHaveAttribute('data-session-id', 'pty1')

    await act(async () => {
      seedChats([liveChat({ id: 'c1', runnerId: 'r2', pty: 'pty2', provider: 'provider-a' })])
    })

    const after = await screen.findByTestId('xterm')
    expect(after).toHaveAttribute('data-session-id', 'pty2')
    expect(after).toBe(before)
    expect(paneOf(store, paneId)).toMatchObject({ chatId: 'c1', runnerId: 'r2' })
    expect(screen.getByTestId('provider-switch').getAttribute('data-current')).toBe('provider-a')
  })

  describe('chat zoom', () => {
    it('applies the zoom-store level as CSS zoom on the chat surface', async () => {
      useZoomStore.setState({ zoom: 1.4 })
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      const paneId = openChatPane(store, 'c1', 'r1')
      await renderPane(store, paneId)

      expect(screen.getByTestId('agent-chat-surface')).toHaveStyle({ zoom: '1.4' })
    })

    it('follows the store live as it changes', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      const paneId = openChatPane(store, 'c1', 'r1')
      await renderPane(store, paneId)

      expect(screen.getByTestId('agent-chat-surface')).toHaveStyle({ zoom: '1' })

      await act(async () => {
        useZoomStore.getState().actions.zoomIn()
      })

      expect(screen.getByTestId('agent-chat-surface')).toHaveStyle({ zoom: '1.1' })
    })
  })

  describe('terminal_wait on a chat that already has messages', () => {
    it('mutates the composer into a signpost instead of duplicating a pane-level banner', async () => {
      const store = seedWorkspace([
        liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1', provider: 'provider-a' }),
      ])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))
      expect(screen.getByRole('textbox', { name: /message the agent/i })).toBeInTheDocument()

      await act(async () => {
        setChatTerminalWait('c1', { kind: 'workspace_trust' })
      })

      expect(screen.getByText(/waiting for you to trust the workspace/i)).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Terminal' })).toBeInTheDocument()
      expect(screen.queryByTestId('agent-terminal-wait')).not.toBeInTheDocument()
      expect(screen.queryByRole('textbox', { name: /message the agent/i })).not.toBeInTheDocument()
    })
  })
})

describe('AgentChatPane view toggle', () => {
  describe('the retired view chord', () => {
    it.each([{ metaKey: true }, { ctrlKey: true }])(
      'leaves the view alone on mod+/, which belongs to the shell (%o)',
      async (modifier) => {
        const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
        await renderPane(store, openChatPane(store, 'c1', 'r1'))

        const event = new KeyboardEvent('keydown', { key: '/', cancelable: true, ...modifier })
        await act(async () => {
          window.dispatchEvent(event)
        })

        expect(screen.getByRole('tab', { name: /^chat$/i })).toHaveAttribute(
          'aria-selected',
          'true',
        )
        expect(event.defaultPrevented).toBe(false)
      },
    )
  })

  it('shows a terminal-born chat its own PTY without asking for an attach', async () => {
    const store = seedWorkspace([
      liveChat({
        id: 'c1',
        runnerId: 'r1',
        pty: 'pty1',
        provider: 'provider-b',
        surface: 'terminal',
      }),
    ])
    setProviders([providers[0], { ...providers[1], hotswap: false }])

    await renderPane(store, openChatPane(store, 'c1', 'r1'))

    expect(switchToTerminalFn).not.toHaveBeenCalled()
    expect(screen.getByRole('tab', { name: /^terminal$/i })).toHaveAttribute(
      'aria-selected',
      'true',
    )
    expect(screen.getByTestId('xterm')).toHaveAttribute('data-session-id', 'pty1')
  })

  describe('a thread’s terminal on a phone', () => {
    const surface = (name: 'terminal' | 'chat') => screen.getByTestId(`agent-${name}-surface`)
    const tab = (name: RegExp) => screen.getByRole('tab', { name })
    const bars = () => [...document.querySelectorAll<HTMLElement>('.underbar')]

    beforeEach(() => setDevice('phone'))
    afterEach(() => setDevice('computer'))

    it.each([
      ['a running session', () => liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' }), 'r1'],
      ['a session that ended', () => dormantChat({ id: 'c1' }), ''],
    ])(
      'moves the chat’s bar under the terminal of %s, and back again',
      async (_case, chat, runner) => {
        seedFeed('c1', spokenIn('c1'))
        const store = seedWorkspace([chat()])
        await renderPane(store, openChatPane(store, 'c1', runner))
        expect(surface('chat')).toContainElement(tab(/^chat$/i))

        await act(async () => fireEvent.click(tab(/^terminal$/i)))

        expect(bars()).toHaveLength(1)
        expect(surface('terminal')).toContainElement(bars()[0])
        expect(surface('terminal')).toContainElement(tab(/^terminal$/i))
        expect(tab(/^terminal$/i)).toHaveAttribute('aria-selected', 'true')

        await act(async () => fireEvent.click(tab(/^chat$/i)))

        expect(bars()).toHaveLength(1)
        expect(surface('chat')).toContainElement(bars()[0])
      },
    )

    it('has its bar in place before anything was said or started', async () => {
      const store = seedWorkspace([dormantChat({ id: 'c1' })])
      await renderPane(store, openChatPane(store, 'c1', ''))

      await act(async () => fireEvent.click(tab(/^terminal$/i)))

      expect(screen.getByTestId('pane-resume')).toBeInTheDocument()
      expect(surface('terminal')).toContainElement(bars()[0])
      expect(surface('terminal')).toContainElement(tab(/^terminal$/i))
    })
  })

  describe('React chat presentation', () => {
    it('defaults to Chat while retaining the native terminal as an attach-only fallback', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      expect(screen.getByRole('tab', { name: /^chat$/i })).toHaveAttribute('aria-selected', 'true')
      expect(screen.getByRole('textbox', { name: /message the agent/i })).toBeInTheDocument()
      expect(screen.getByTestId('xterm')).toHaveAttribute('data-attach-only', 'true')

      fireEvent.click(screen.getByRole('tab', { name: /^terminal$/i }))
      expect(screen.getByRole('tab', { name: /^terminal$/i })).toHaveAttribute(
        'aria-selected',
        'true',
      )
      expect(screen.getByTestId('xterm')).toHaveAttribute('data-visible', 'true')
    })

    it('holds prompts queued in Chat while the Terminal shows: counts, cancels, sends on return', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      const turn = ledger('c1', 4)
      seedFeed('c1', [turn.start('turn-2')])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))
      const queueThenShowTerminal = (text: string) => {
        typeAndSend(text)
        fireEvent.click(screen.getByRole('tab', { name: /^terminal$/i }))
        expect(screen.getByText(/1 prompt pending in Chat/i)).toBeInTheDocument()
      }
      queueThenShowTerminal('cancelled from there')
      fireEvent.click(screen.getByRole('button', { name: /cancel unsent prompts/i }))
      expect(screen.queryByText(/pending in Chat/i)).not.toBeInTheDocument()
      fireEvent.click(screen.getByRole('tab', { name: /^chat$/i }))
      queueThenShowTerminal('queued while busy')
      await act(async () => seedFeed('c1', [turn.end('turn-2')]))
      expect(submitPromptFn).not.toHaveBeenCalled()
      fireEvent.click(screen.getByRole('button', { name: /return to chat/i }))
      await vi.waitFor(() => expect(submitPromptFn).toHaveBeenCalledTimes(1))
      expect(submitPromptFn.mock.calls[0]?.[0].text).toBe('queued while busy')
    })

    it('takes a non-hotswap chat back to its chat channel before sending what waited', async () => {
      const store = seedWorkspace([liveChatNoTerminal({ id: 'c1', runnerId: 'r1' })])
      setProviders([providers[0], { ...providers[1], hotswap: false }])
      switchToTerminalFn.mockImplementation(async () =>
        writeChat({ id: 'c1', surface: 'terminal' }),
      )
      switchToNativeFn.mockImplementation(async () => writeChat({ id: 'c1', surface: undefined }))
      await renderPane(store, openChatPane(store, 'c1', 'r1'))
      await act(async () => fireEvent.click(screen.getByRole('tab', { name: /^terminal$/i })))
      typeAndSend('held for the chat channel')
      fireEvent.click(screen.getByRole('button', { name: /return to chat/i }))
      await vi.waitFor(() => expect(submitPromptFn).toHaveBeenCalledTimes(1))
      expect(switchToNativeFn).toHaveBeenCalledWith('w1', 'c1')
    })

    it('blocks dropdown provider switches through submission and hook confirmation', async () => {
      const submitted = deferred<{ runnerId: string; terminalSessionId: string }>()
      submitPromptFn.mockReturnValue(submitted.promise)
      const store = seedWorkspace([
        liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1', provider: 'provider-a' }),
      ])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      typeAndSend('deliver exactly once')
      await vi.waitFor(() => expect(submitPromptFn).toHaveBeenCalledTimes(1))

      expect(screen.queryByTestId('provider-switch')).toBeNull()
      await act(async () => {
        fireEvent.click(screen.getByLabelText('Terminal'))
      })
      expect(screen.getByTestId('provider-switch')).toBeDisabled()
      fireEvent.click(screen.getByTestId('provider-switch'))
      expect(switchProviderFn).not.toHaveBeenCalled()

      await act(async () => {
        submitted.resolve({ runnerId: 'r-prompt', terminalSessionId: 'pty-prompt' })
      })
      expect(screen.getByTestId('provider-switch')).toBeDisabled()
      fireEvent.click(screen.getByTestId('provider-switch'))
      expect(switchProviderFn).not.toHaveBeenCalled()
    })

    it('offers no provider switch while the chat is working', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      setChatWorking('c1', true)
      await renderPane(store, openChatPane(store, 'c1', 'r1'))
      await act(async () => {
        fireEvent.click(screen.getByLabelText('Terminal'))
      })

      expect(screen.getByTestId('provider-switch')).toBeDisabled()
      await act(async () => setChatWorking('c1', false))
      expect(screen.getByTestId('provider-switch')).toBeEnabled()
    })

    it('reconciles a failed send to dormant instead of retaining a dead PTY attachment', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      submitPromptFn.mockRejectedValue(new ApiError('replacement failed', 500))
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      typeAndSend('trigger replacement')
      await act(async () => writeChat(dormantChat({ id: 'c1' })))

      await vi.waitFor(() => expect(chatStore.getState().outbox.c1?.[0]?.state).toBe('failed'))
      expect(chatStore.getState().outbox.c1?.[0]?.error).toBe('replacement failed')
      expect(screen.queryByTestId('agent-session-note')).not.toBeInTheDocument()
      expect(screen.queryByTestId('xterm')).not.toBeInTheDocument()
    })
  })
})
