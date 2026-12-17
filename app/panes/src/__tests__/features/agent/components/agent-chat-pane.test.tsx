import { createElement } from 'react'
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { platform } from '@/__tests__/__fixtures__/pane-platform'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { WorkspaceStoreContext } from '@/features/workspace/stores/workspace-context'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { heldScopes } from '@/__tests__/__fixtures__/stream-daemon'
import { wsManager } from '@/core/stream/ws-manager'
import { AgentChatPaneGate as AgentChatPane } from '@/features/agent/components/agent-chat-pane-gate'
import { useZoomStore } from '@/features/window/stores/zoom-store'
import {
  seedChats,
  setChatTerminalWait,
  setChatWorking,
  setProviders,
  writeChat,
} from '@/__tests__/__fixtures__/agent-chat'
import {
  dormantChat,
  landOnTerminal,
  liveChat,
  liveChatNoTerminal,
  openChatPane,
  PaneHost,
  paneOf,
  type Store,
  providers,
  renderPane,
  resumeChatFn,
  seedWorkspace,
  submitPromptFn,
  switchProviderFn,
  switchToNativeFn,
  switchToTerminalFn,
  toastErrorFn,
  typeAndSend,
  unseededWorkspace,
} from '@/__tests__/__fixtures__/agent-chat-pane'
import { ApiError } from '@/lib/errors/api-error'
import { chatStore } from '@/features/agent/stores/chat-store'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/ledger-rows'
import { useKeymapStore } from '@/features/keymaps/stores/store'
import { setActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { pressHandledByContent } from '@/__tests__/__fixtures__/key-content-handled'
import { deferred } from '@/__tests__/__fixtures__/deferred'

vi.mock(
  '@/utils/platform',
  async () => (await import('@/__tests__/__fixtures__/pane-platform')).platformModule,
)

async function attachTerminal(runnerId: string) {
  await Promise.resolve()
  const attached = { id: 'c1', runnerId, pty: 'p', provider: 'provider-b', surface: 'terminal' }
  writeChat(liveChat(attached as Parameters<typeof liveChat>[0]))
}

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
  it('drops the left-only chat gutter on the phone', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    const paneId = openChatPane(store, 'c1', 'r1')
    await renderPane(store, paneId)
    expect(document.querySelector('.agent-chat-pane')).not.toHaveAttribute('data-touch')
    cleanup()

    platform.mobile = true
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

  it('threads isActivePane=false through to the terminal', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    const paneId = openChatPane(store, 'c1', 'r1')
    await mountGate(store, paneId, { isActivePane: false, isVisible: true })

    const xterm = await screen.findByTestId('xterm')
    expect(xterm.getAttribute('data-active')).toBe('false')
    expect(xterm.getAttribute('data-visible')).toBe('false')
  })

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

describe('AgentChatPane provider switch', () => {
  describe('the cycle provider chord', () => {
    beforeEach(() => {
      useKeymapStore.getState().actions.setOverride('agent.cycleProvider', 'mod+shift+k')
    })
    afterEach(() => {
      useKeymapStore.getState().actions.resetOverrides()
    })

    const pressCycle = async () => {
      await act(async () => {
        window.dispatchEvent(
          new KeyboardEvent('keydown', { key: 'k', metaKey: true, shiftKey: true }),
        )
      })
    }

    it('switches only the chat of the active workspace', async () => {
      const hidden = seedWorkspace(
        [liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })],
        'w-hidden',
      )
      const hiddenPaneId = openChatPane(hidden, 'c1', 'r1', 'Chat', 'w-hidden')
      const shown = seedWorkspace([liveChat({ id: 'c2', runnerId: 'r2', pty: 'pty2' })], 'w-shown')
      const shownPaneId = openChatPane(shown, 'c2', 'r2', 'Chat', 'w-shown')
      await renderPane(hidden, hiddenPaneId)
      await renderPane(shown, shownPaneId)
      setActiveWorkspaceId('w-shown')

      await pressCycle()

      expect(switchProviderFn).toHaveBeenCalledTimes(1)
      expect(switchProviderFn.mock.calls[0]?.slice(0, 3)).toEqual(['w-shown', 'c2', 'provider-a'])
    })

    it('leaves the chord with focused content that handled it', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      await act(async () => {
        pressHandledByContent({ key: 'k', metaKey: true, shiftKey: true })
      })

      expect(switchProviderFn).not.toHaveBeenCalled()
    })

    it('is ignored by a hidden chat', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      const paneId = openChatPane(store, 'c1', 'r1')
      await act(async () => {
        render(
          createElement(
            WorkspaceStoreContext.Provider,
            { value: store },
            createElement(PaneHost, { paneId, isVisible: false }),
          ),
        )
      })

      await pressCycle()

      expect(switchProviderFn).not.toHaveBeenCalled()
    })
  })

  describe('provider switch', () => {
    beforeEach(landOnTerminal)

    it('renders the switcher beneath the terminal at the chat provider', async () => {
      const store = seedWorkspace([
        liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1', provider: 'provider-b' }),
      ])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      const footerControl = screen.getByTestId('provider-switch')
      expect(footerControl.getAttribute('data-current')).toBe('provider-b')
      expect(footerControl.getAttribute('data-count')).toBe('2')
    })

    it('is one flat surface — no card, and the switcher shares the terminal column', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      expect(document.querySelector('[data-slot="frame"]')).toBeNull()
      expect(document.querySelector('[data-slot="frame-panel"]')).toBeNull()

      const term = screen.getByTestId('xterm')
      const pill = screen.getByTestId('provider-switch')
      const column = term.closest('[data-slot="chat-column"]')
      expect(column).toBe(pill.closest('[data-slot="chat-column"]'))

      expect(term.getAttribute('data-flush')).toBe('true')
    })

    it('switches the provider on the chat the runner is in NOW, not the one the tab opened on', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      const paneId = openChatPane(store, 'c1', 'r1')
      await renderPane(store, paneId)

      await act(async () => {
        seedChats([dormantChat({ id: 'c1' }), liveChat({ id: 'c2', runnerId: 'r1', pty: 'pty1' })])
      })

      await act(async () => {
        fireEvent.click(screen.getByTestId('provider-switch'))
      })

      expect(switchProviderFn).toHaveBeenCalledWith('w1', 'c2', 'provider-b', 'terminal')
    })

    it('surfaces a toast when the switch rejects (target CLI missing / spawn failed)', async () => {
      const err = vi.spyOn(console, 'error').mockImplementation(() => {})
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      switchProviderFn.mockRejectedValue(
        new ApiError('terminal: command not found: provider-b', 424),
      )
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      await act(async () => {
        fireEvent.click(screen.getByTestId('provider-switch'))
      })

      expect(toastErrorFn).toHaveBeenCalledTimes(1)
      const [title, description] = toastErrorFn.mock.calls[0] as [string, string]
      expect(title).toContain('Provider B')
      expect(title).toMatch(/isn.t installed/)
      expect(description).toMatch(/PATH/)
      expect(err).toHaveBeenCalled()
      err.mockRestore()
    })

    it('shows no toast when the switch succeeds', async () => {
      const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      await act(async () => {
        fireEvent.click(screen.getByTestId('provider-switch'))
      })

      expect(switchProviderFn).toHaveBeenCalledWith('w1', 'c1', 'provider-b', 'terminal')
      expect(toastErrorFn).not.toHaveBeenCalled()
    })

    it('re-requests an attach when switching TO a non-hotswap provider while already on the terminal surface', async () => {
      const store = seedWorkspace([
        liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1', provider: 'provider-a' }),
      ])
      setProviders([providers[0], { ...providers[1], hotswap: false }])
      switchProviderFn.mockImplementation(() => {
        writeChat(liveChatNoTerminal({ id: 'c1', runnerId: 'r2' }))
        return Promise.resolve('r2')
      })
      switchToTerminalFn.mockImplementation(() => attachTerminal('r2'))
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      await act(async () => {
        fireEvent.click(screen.getByTestId('provider-switch'))
      })

      await vi.waitFor(() => expect(switchToTerminalFn).toHaveBeenCalledWith('w1', 'c1'))
      expect(await screen.findByTestId('xterm')).toHaveAttribute('data-session-id', 'p')
      expect(screen.queryByText(/no terminal view attached/i)).not.toBeInTheDocument()
    })
  })
})
