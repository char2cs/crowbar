import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { chatSession } from '@/entries/chat-pane/chat-session'
import { windowHeader } from '@/entries/window/follow-window-header'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { fillPane } from '@/features/panes/lib/view/view-ops'
import { initialViewState } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { recordCarriedPrompt } from '@/features/agent/stores/sending/prompt-sender'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'

const chat = vi.hoisted(() => ({ title: '', workspaceId: '' }))

vi.mock('@/features/agent/hooks/chat/use-chat-entity', () => ({
  useChatField: (_chatId: string, pick: (chat: unknown) => unknown) =>
    pick({ workspaceId: chat.workspaceId, title: chat.title }),
}))

vi.mock('@/features/agent/pane/agent-chat-pane-gate', () => ({
  AgentChatPaneGate: (props: {
    belowOverlayHeader?: boolean
    wsId: string
    draftSurface?: string
    isVisible: boolean
    onDismissDraft?: () => void
  }) => (
    <div
      data-testid="gate"
      data-ws={props.wsId}
      data-below={String(props.belowOverlayHeader)}
      data-surface={props.draftSurface}
      data-visible={String(props.isVisible)}
    >
      <button onClick={props.onDismissDraft}>Dismiss</button>
    </div>
  ),
}))

vi.mock('@/entries/chat-pane/chat-pane-header', () => ({
  useThreadChips: (client: { threadChips: () => unknown[] }) => client.threadChips(),
  ChatPaneHeader: (props: {
    chips?: { action?: string }[]
    onChip?: (chip: { action?: string }) => void
    onToggleIde?: () => void
  }) => (
    <div data-testid="header">
      {props.onChip &&
        props.chips?.map((chip) => (
          <button key={chip.action} onClick={() => props.onChip?.(chip)}>
            Review changes
          </button>
        ))}
      {props.onToggleIde && <button onClick={props.onToggleIde}>Open IDE shell</button>}
    </div>
  ),
}))

const { ChatPaneHost } = await import('@/entries/chat-pane/chat-pane-host')

const REVIEW = { extensionId: 'git', segments: [], action: 'git.openReview' }

function clientOf(over: Partial<Parameters<typeof ChatPaneHost>[0]['client']> = {}) {
  return {
    setTitle: vi.fn(),
    setParams: vi.fn(),
    runCommand: vi.fn(),
    slotAction: vi.fn(),
    setHeight: vi.fn(),
    threadChips: () => [REVIEW],
    onThreadChips: () => () => {},
    ...windowControls(),
    ...over,
  }
}

function windowControls() {
  return { moveWindow: vi.fn(), closeWindow: vi.fn() }
}

afterEach(() => {
  windowHeader.setState(windowHeader.getInitialState(), true)
  leaveSheetShell()
  chat.title = ''
  chat.workspaceId = ''
  resetChatStore()
  chatSession.setState({ chatId: null, active: false, surface: 'pane', awaiting: false })
})

describe('ChatPaneHost', () => {
  it.each(['chat-1', 'draft-1'])('draws no header for %s when the shell draws it', (chatId) => {
    windowHeader.setState({ height: 48 })
    enterSheetShell('header')
    chatSession.setState({ chatId, active: true })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.getByTestId('gate')).toBeTruthy()
    expect(screen.queryByTestId('header')).toBeNull()
    expect(screen.queryByTestId('window-grip')).toBeNull()
  })

  it.each([
    ['sends the chat title to the shell tab', 'Fix pricing rounding', 1],
    ['leaves the shell label alone while the chat is untitled', '', 0],
  ])('%s', (_name, title, sent) => {
    chat.title = title
    chatSession.setState({ chatId: 'chat-1' })
    const setTitle = vi.fn()
    render(<ChatPaneHost client={clientOf({ setTitle })} />)
    expect(setTitle).toHaveBeenCalledTimes(sent)
  })

  it('names the tab after the sent prompt until the chat has a title', () => {
    recordCarriedPrompt('chat-1', '\n  Fix pricing rounding  \nand tax')
    chatSession.setState({ chatId: 'chat-1', active: true })
    const setTitle = vi.fn()
    render(<ChatPaneHost client={clientOf({ setTitle })} />)
    expect(setTitle).toHaveBeenCalledExactlyOnceWith('Fix pricing rounding')
  })

  it('names the tab with the name of a mentioned thread, not its link', () => {
    recordCarriedPrompt('chat-1', 'Go on from [Ledger](chats/t2)')
    chatSession.setState({ chatId: 'chat-1', active: true })
    const setTitle = vi.fn()
    render(<ChatPaneHost client={clientOf({ setTitle })} />)
    expect(setTitle).toHaveBeenCalledExactlyOnceWith('Go on from Ledger')
  })

  it('draws the chat surface under the identity row, not behind it', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.getByTestId('header')).toBeTruthy()
    expect(screen.getByTestId('gate').dataset.below).toBe('undefined')
    const room = screen.getByTestId('gate').parentElement
    expect(room?.previousElementSibling).toBe(screen.getByTestId('header'))
  })

  it('runs a chip as the slot action of its extension and the IDE button as a command', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true })
    const runCommand = vi.fn()
    const slotAction = vi.fn()
    render(<ChatPaneHost client={clientOf({ runCommand, slotAction })} />)
    screen.getByRole('button', { name: 'Review changes' }).click()
    screen.getByRole('button', { name: 'Open IDE shell' }).click()
    expect(slotAction.mock.calls).toEqual([['git', 'git.openReview']])
    expect(runCommand.mock.calls).toEqual([['panes.toggleEditor']])
  })

  it('draws the identity row and the waiting chat while its host has not named the workspace', () => {
    chatSession.setState({ chatId: 'chat-1', active: true })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.queryByTestId('header')).not.toBeNull()
    expect(screen.queryByTestId('gate')).not.toBeNull()
  })

  it.each([
    ['a thread the list has not named yet', 'chat-1', 'chat-1'],
    ['a draft', 'draft-1', ''],
  ])('reads %s through the workspace "%s" is', (_name, chatId, wsId) => {
    chatSession.setState({ chatId, active: true })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.getByTestId('gate').getAttribute('data-ws')).toBe(wsId)
  })

  it('draws no header over a draft, and asks the shell to dismiss it', () => {
    const draftPane = { chatId: 'draft-1', runnerId: null, projectId: 'p1', workspaceId: 'ws-1' }
    windowPaneStore.setState((state) => {
      Object.assign(state, initialViewState())
      fillPane(state, ROOT_PANE_ID, draftPane)
      return state
    })
    chatSession.setState({ chatId: 'draft-1', active: true, surface: 'modal' })
    const runCommand = vi.fn()
    render(<ChatPaneHost client={clientOf({ runCommand })} />)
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
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.getByTestId('gate').dataset.visible).toBe(visible)
  })

  it('greets on a new thread that a phone shows before the keyboard is in it', () => {
    enterSheetShell('header')
    chatSession.setState({ chatId: 'draft-1', active: false })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.getByTestId('gate').dataset.visible).toBe('true')
  })

  it('offers no IDE button or review chip while the chat awaits its first message', () => {
    chat.workspaceId = 'ws-1'
    chatSession.setState({ chatId: 'chat-1', active: true, awaiting: true })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.getByTestId('header')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Review changes' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Open IDE shell' })).toBeNull()
  })

  it('moves its window from a draft that sits in the window corner and closes it from the button', async () => {
    windowHeader.setState({ inset: 44, height: 42, close: true })
    chatSession.setState({ chatId: 'draft-1', active: true })
    const controls = windowControls()
    render(<ChatPaneHost client={clientOf(controls)} />)
    const grip = screen.getByTestId('window-grip')
    fireEvent.mouseDown(grip, { button: 0 })
    fireEvent.mouseDown(grip, { button: 2 })
    screen.getByRole('button', { name: 'Close window' }).click()
    expect(controls.moveWindow).toHaveBeenCalledTimes(1)
    expect(controls.closeWindow).toHaveBeenCalledTimes(1)
  })

  it('draws no grip over a draft away from the window corner', () => {
    chatSession.setState({ chatId: 'draft-1', active: true })
    render(<ChatPaneHost client={clientOf()} />)
    expect(screen.queryByTestId('window-grip')).toBeNull()
  })
})
