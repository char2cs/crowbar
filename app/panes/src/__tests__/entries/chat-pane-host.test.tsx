import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { chatSession } from '@/entries/chat-session'
import { windowHeader } from '@/entries/follow-window-header'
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
  AgentChatPaneGate: (props: {
    belowOverlayHeader?: boolean
    draftSurface?: string
    isVisible: boolean
    onDismissDraft?: () => void
  }) => (
    <div
      data-testid="gate"
      data-below={String(props.belowOverlayHeader)}
      data-surface={props.draftSurface}
      data-visible={String(props.isVisible)}
    >
      <button onClick={props.onDismissDraft}>Dismiss</button>
    </div>
  ),
}))

vi.mock('@/entries/chat-pane-header', () => ({
  ChatPaneHeader: (props: { onOpenReview?: () => void; onToggleIde?: () => void }) => (
    <div data-testid="header">
      {props.onOpenReview && <button onClick={props.onOpenReview}>Review changes</button>}
      {props.onToggleIde && <button onClick={props.onToggleIde}>Open IDE shell</button>}
    </div>
  ),
}))

const { ChatPaneHost } = await import('@/entries/chat-pane-host')

function windowControls() {
  return { moveWindow: vi.fn(), closeWindow: vi.fn() }
}

afterEach(() => {
  windowHeader.setState(windowHeader.getInitialState(), true)
  chat.title = ''
  chat.workspaceId = ''
  chatSession.setState({ chatId: null, active: false, surface: 'pane', awaiting: false })
})

describe('ChatPaneHost', () => {
  it.each([
    ['sends the chat title to the shell tab', 'Fix pricing rounding', 1],
    ['leaves the shell label alone while the chat is untitled', '', 0],
  ])('%s', (_name, title, sent) => {
    chat.title = title
    const setTitle = vi.fn()
    render(
      <ChatPaneHost
        client={{ setTitle, runCommand: vi.fn(), setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(setTitle).toHaveBeenCalledTimes(sent)
  })

  it('draws the chat surface under the identity row, not behind it', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true })
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand: vi.fn(), setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(screen.getByTestId('header')).toBeTruthy()
    expect(screen.getByTestId('gate').dataset.below).toBe('undefined')
    const room = screen.getByTestId('gate').parentElement
    expect(room?.previousElementSibling).toBe(screen.getByTestId('header'))
  })

  it('sends the header buttons to the shell as commands', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true })
    const runCommand = vi.fn()
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand, setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    screen.getByRole('button', { name: 'Review changes' }).click()
    screen.getByRole('button', { name: 'Open IDE shell' }).click()
    expect(runCommand.mock.calls).toEqual([['git.openReview'], ['panes.toggleEditor']])
  })

  it('draws the identity row and the waiting chat while its host has not named the workspace', () => {
    chatSession.setState({ chatId: 'chat-1', active: true })
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand: vi.fn(), setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(screen.queryByTestId('header')).not.toBeNull()
    expect(screen.queryByTestId('gate')).not.toBeNull()
  })

  it('draws no header over a draft, and asks the shell to dismiss it', () => {
    windowPaneStore.setState((state) => {
      Object.assign(state, initialViewState())
      fillPane(state, ROOT_PANE_ID, 'draft-1', null, 'p1', 'ws-1')
      return state
    })
    chatSession.setState({ chatId: 'draft-1', active: true, surface: 'modal' })
    const runCommand = vi.fn()
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand, setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(screen.queryByTestId('header')).toBeNull()
    expect(screen.getByTestId('gate').dataset.surface).toBe('modal')
    screen.getByRole('button', { name: 'Dismiss' }).click()
    expect(runCommand.mock.calls).toEqual([['newThread.dismiss']])
  })

  it.each([
    ['takes a composer the shell deactivated as hidden', 'draft-1', false, 'false'],
    ['takes an activated composer as visible', 'draft-1', true, 'true'],
    ['keeps an unfocused chat visible', 'chat-1', false, 'true'],
  ])('%s', (_name, chatId, active, visible) => {
    chatSession.setState({ chatId, active })
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand: vi.fn(), setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(screen.getByTestId('gate').dataset.visible).toBe(visible)
  })

  it('offers no IDE button or review chip while the chat awaits its first message', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true, awaiting: true })
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand: vi.fn(), setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(screen.getByTestId('header')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Review changes' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Open IDE shell' })).toBeNull()
  })

  it('moves its window from a draft that sits in the window corner and closes it from the button', async () => {
    windowHeader.setState({ inset: 44, height: 42, close: true })
    chatSession.setState({ chatId: 'draft-1', active: true })
    const controls = windowControls()
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand: vi.fn(), setHeight: vi.fn(), ...controls }}
      />,
    )
    const grip = screen.getByTestId('window-grip')
    fireEvent.mouseDown(grip, { button: 0 })
    fireEvent.mouseDown(grip, { button: 2 })
    screen.getByRole('button', { name: 'Close window' }).click()
    expect(controls.moveWindow).toHaveBeenCalledTimes(1)
    expect(controls.closeWindow).toHaveBeenCalledTimes(1)
  })

  it('draws no grip over a draft away from the window corner', () => {
    chatSession.setState({ chatId: 'draft-1', active: true })
    render(
      <ChatPaneHost
        client={{ setTitle: vi.fn(), runCommand: vi.fn(), setHeight: vi.fn(), ...windowControls() }}
      />,
    )
    expect(screen.queryByTestId('window-grip')).toBeNull()
  })
})
