import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { chatSession } from '@/entries/chat-session'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { fillPane } from '@/features/panes/lib/view-ops'
import { initialViewState } from '@/features/panes/lib/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const chat = vi.hoisted(() => ({ title: '', workspaceId: '' }))

vi.mock('@/features/agent/hooks/use-chat-entity', () => ({
  useChatField: (_chatId: string, pick: (chat: unknown) => unknown) =>
    pick({ workspaceId: chat.workspaceId, title: chat.title }),
}))

vi.mock('@/features/agent/components/agent-chat-pane-gate', () => ({
  AgentChatPaneGate: ({ belowOverlayHeader }: { belowOverlayHeader?: boolean }) => (
    <div data-testid="gate" data-below={String(belowOverlayHeader)} />
  ),
}))

vi.mock('@/entries/chat-pane-header', () => ({
  ChatPaneHeader: (props: { onOpenReview: () => void; onToggleIde: () => void }) => (
    <div data-testid="header">
      <button onClick={props.onOpenReview}>Review changes</button>
      <button onClick={props.onToggleIde}>Open IDE shell</button>
    </div>
  ),
}))

const { ChatPaneHost } = await import('@/entries/chat-pane-host')

afterEach(() => {
  chat.title = ''
  chat.workspaceId = ''
  chatSession.setState({ chatId: null, active: false })
})

describe('ChatPaneHost', () => {
  it.each([
    ['sends the chat title to the shell tab', 'Fix pricing rounding', 1],
    ['leaves the shell label alone while the chat is untitled', '', 0],
  ])('%s', (_name, title, sent) => {
    chat.title = title
    const setTitle = vi.fn()
    render(<ChatPaneHost client={{ setTitle, runCommand: vi.fn() }} />)
    expect(setTitle).toHaveBeenCalledTimes(sent)
  })

  it('draws the chat surface under the identity row, not behind it', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true })
    render(<ChatPaneHost client={{ setTitle: vi.fn(), runCommand: vi.fn() }} />)
    expect(screen.getByTestId('header')).toBeTruthy()
    expect(screen.getByTestId('gate').dataset.below).toBe('undefined')
  })

  it('sends the header buttons to the shell as commands', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true })
    const runCommand = vi.fn()
    render(<ChatPaneHost client={{ setTitle: vi.fn(), runCommand }} />)
    screen.getByRole('button', { name: 'Review changes' }).click()
    screen.getByRole('button', { name: 'Open IDE shell' }).click()
    expect(runCommand.mock.calls).toEqual([['git.openReview'], ['panes.toggleEditor']])
  })

  it('draws the identity row and the waiting chat while its host has not named the workspace', () => {
    chatSession.setState({ chatId: 'chat-1', active: true })
    render(<ChatPaneHost client={{ setTitle: vi.fn(), runCommand: vi.fn() }} />)
    expect(screen.queryByTestId('header')).not.toBeNull()
    expect(screen.queryByTestId('gate')).not.toBeNull()
  })

  it('draws a draft, which has no chat yet, in the workspace its pane names, under its identity row', () => {
    windowPaneStore.setState((state) => {
      Object.assign(state, initialViewState())
      fillPane(state, ROOT_PANE_ID, 'draft-1', null, 'p1', 'ws-1')
      return state
    })
    chatSession.setState({ chatId: 'draft-1', active: true })
    render(<ChatPaneHost client={{ setTitle: vi.fn(), runCommand: vi.fn() }} />)
    expect(screen.getByTestId('gate')).toBeTruthy()
    expect(screen.getByTestId('header')).toBeTruthy()
  })
})
