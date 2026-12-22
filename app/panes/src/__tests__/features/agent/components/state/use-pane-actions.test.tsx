import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { seedChats, setProviders, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  dormantChat,
  landOnTerminal,
  liveChat,
  liveChatNoTerminal,
  openChatPane,
  PaneHost,
  providers,
  renderPane,
  seedWorkspace,
  startingChat,
  switchProviderFn,
  switchToTerminalFn,
  toastErrorFn,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'
import { createElement } from 'react'
import { ApiError } from '@/lib/errors/problem/api-error'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { useKeymapStore } from '@/features/keymaps/stores/store'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import { pressHandledByContent } from '@/__tests__/__fixtures__/key-content-handled'

vi.mock(
  '@/lib/shell/platform',
  async () => (await import('@/__tests__/__fixtures__/panes/pane-platform')).platformModule,
)

const idle = liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })

describe('usePaneActions', () => {
  it.each([
    { title: 'switches the provider of an idle chat', chat: idle, runner: 'r1', calls: 1 },
    {
      title: 'will not switch while the chat is working',
      chat: { ...idle, working: true } satisfies AgentChat,
      runner: 'r1',
      calls: 0,
    },
    {
      title: 'will not switch while the chat is starting',
      chat: startingChat({ id: 'c1' }),
      runner: '',
      calls: 0,
    },
  ])('$title', async ({ chat, runner, calls }) => {
    landOnTerminal()
    const store = seedWorkspace([chat])
    await renderPane(store, openChatPane(store, 'c1', runner))
    await act(async () => {
      fireEvent.click(screen.getByTestId('provider-switch'))
    })
    expect(switchProviderFn).toHaveBeenCalledTimes(calls)
  })
})

async function attachTerminal(runnerId: string) {
  await Promise.resolve()
  const attached = { id: 'c1', runnerId, pty: 'p', provider: 'provider-b', surface: 'terminal' }
  writeChat(liveChat(attached as Parameters<typeof liveChat>[0]))
}

describe('usePaneActions through the pane', () => {
  describe('switching to the terminal', () => {
    const seedNonHotswap = () => {
      const store = seedWorkspace([liveChatNoTerminal({ id: 'c1', runnerId: 'r1' })])
      setProviders([providers[0], { ...providers[1], hotswap: false }])
      return store
    }

    it('calls switchToTerminal, never a direct presentation flip, when an idle non-hotswap provider is asked for its terminal', async () => {
      const store = seedNonHotswap()
      switchToTerminalFn.mockImplementation(() => attachTerminal('r1'))
      await renderPane(store, openChatPane(store, 'c1', 'r1'))
      const tab = () => screen.getByRole('tab', { name: /^terminal$/i })

      fireEvent.click(tab())

      expect(tab()).toHaveAttribute('aria-selected', 'false')
      await vi.waitFor(() => expect(switchToTerminalFn).toHaveBeenCalledWith('w1', 'c1'))
      expect(await screen.findByTestId('xterm')).toHaveAttribute('data-session-id', 'p')
      await vi.waitFor(() => expect(tab()).toHaveAttribute('aria-selected', 'true'))
    })

    it('toasts when switchToTerminal is refused, instead of silently doing nothing', async () => {
      const store = seedNonHotswap()
      switchToTerminalFn.mockRejectedValue(
        new ApiError('agent: provider cannot hand a live turn to its native view: conflict', 409),
      )
      await renderPane(store, openChatPane(store, 'c1', 'r1'))

      fireEvent.click(screen.getByRole('tab', { name: /^terminal$/i }))

      await vi.waitFor(() => expect(toastErrorFn).toHaveBeenCalledTimes(1))
      const [title] = toastErrorFn.mock.calls[0] as [string, string]
      expect(title).toContain('Provider B')
      expect(screen.queryByTestId('xterm')).toBeNull()
      expect(screen.getByRole('tab', { name: /^terminal$/i })).toHaveAttribute(
        'aria-selected',
        'false',
      )
    })
  })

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
