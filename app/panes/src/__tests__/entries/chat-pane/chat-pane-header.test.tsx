import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { windowHeader } from '@/entries/window/follow-window-header'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { useChatHeaderSlotElement } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'
import type { SlotChip } from '@/sdk/slot/slot-chip'

const header = vi.hoisted(() => ({ model: null as unknown }))
const rename = vi.hoisted(() => vi.fn())

vi.mock('@/features/tabs/hooks/use-chat-thread-header-model', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useChatThreadHeaderModel: () => header.model,
}))

vi.mock('@/components/sidebar/row/row-actions', () => ({ performRenameChat: rename }))

const { ChatPaneHeader, useThreadChips } = await import('@/entries/chat-pane/chat-pane-header')

const ROUTE: SlotChip = {
  extensionId: 'git',
  segments: [
    { text: 'shop', tone: 'neutral', mono: true },
    { text: '/', tone: 'muted', mono: true },
    { text: 'main', tone: 'accent', mono: true },
  ],
}

const REVIEW: SlotChip = {
  extensionId: 'git',
  icon: 'git-pull-request',
  segments: [
    { text: '+1k', tone: 'positive', mono: false },
    { text: '-2', tone: 'negative', mono: false },
  ],
  tooltip: 'Review changes',
  action: 'git.openReview',
}

function projectModel(): ChatHeaderModel {
  return {
    title: 'Fix pricing rounding',
    working: false,
    lead: null,
    route: { kind: 'project', name: 'Rabbyte' },
  }
}

function SlotProbe() {
  const slot = useChatHeaderSlotElement()
  return <div data-testid="slot">{slot ? 'mounted' : 'none'}</div>
}

interface Wiring {
  chips?: SlotChip[]
  onChip?: (chip: SlotChip & { action: string }) => void
  onToggleIde?: () => void
  wsId?: string | null
}

function renderHeader({ chips, onChip, onToggleIde, wsId = 'ws-1' }: Wiring = {}) {
  return render(
    <ChatHeaderSlotProvider>
      <ChatPaneHeader
        chatId="chat-1"
        wsId={wsId}
        chips={chips}
        onChip={onChip}
        onToggleIde={onToggleIde}
      />
      <SlotProbe />
    </ChatHeaderSlotProvider>,
  )
}

beforeEach(() => {
  resetEntities()
  windowHeader.setState(windowHeader.getInitialState(), true)
  header.model = projectModel()
  rename.mockReset()
})

describe('ChatPaneHeader', () => {
  it('names the chat and the project when no extension pushed chips', () => {
    renderHeader()
    expect(screen.getByText('Fix pricing rounding')).toBeInTheDocument()
    expect(screen.getByText('Rabbyte')).toBeInTheDocument()
  })

  it('draws the pushed route in place of the project, one segment after another', () => {
    renderHeader({ chips: [ROUTE, REVIEW], onChip: vi.fn() })
    expect(screen.getByTestId('chat-thread-header-route')).toHaveTextContent('shop/main')
    expect(screen.queryByText('Rabbyte')).not.toBeInTheDocument()
  })

  it('names the project, as the sidebar draws the thread, once its folder has gone', () => {
    putEntities('folder', [folderRecord({ id: 'f1', spaceId: 'p1' })])
    putEntities('thread', [threadRecord({ thread: 'chat-1', spaceId: 'p1', folderId: 'f1' })])
    renderHeader({ chips: [ROUTE, REVIEW], onChip: vi.fn() })
    expect(screen.getByTestId('chat-thread-header-route')).toHaveTextContent('shop/main')

    act(() => putEntities('folder', [folderRecord({ id: 'f1', spaceId: 'p1', detached: true })]))

    expect(screen.queryByTestId('chat-thread-header-route')).toBeNull()
    expect(screen.getByText('Rabbyte')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Review changes' })).toBeInTheDocument()
  })

  it('draws an action chip with its tones, and runs its action', async () => {
    const onChip = vi.fn()
    renderHeader({ chips: [REVIEW], onChip })
    const review = screen.getByRole('button', { name: 'Review changes' })
    expect(review).toHaveTextContent('+1k-2')
    await userEvent.click(review)
    expect(onChip).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ action: 'git.openReview' }),
    )
  })

  it.each([
    { name: 'draws the icon it knows', chip: REVIEW, label: 'Review changes', icon: true },
    {
      name: 'draws none it does not know',
      chip: { ...REVIEW, icon: 'sparkle' },
      label: 'Review changes',
      icon: false,
    },
    {
      name: 'labels by text with no tooltip',
      chip: { ...REVIEW, tooltip: undefined },
      label: '+1k-2',
      icon: true,
    },
  ])('an action chip $name', ({ chip, label, icon }) => {
    renderHeader({ chips: [chip], onChip: vi.fn() })
    expect(screen.getByRole('button', { name: label }).querySelector('svg') !== null).toBe(icon)
  })

  it('leaves only the title and the project when the extension is off', () => {
    renderHeader({ chips: [], onChip: vi.fn() })
    expect(screen.queryByTestId('chat-thread-header-route')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Review changes' })).not.toBeInTheDocument()
    expect(screen.getByText('Rabbyte')).toBeInTheDocument()
  })

  it('leaves only the title when the chat has no project either', () => {
    header.model = { ...projectModel(), route: null }
    renderHeader()
    expect(screen.getByText('Fix pricing rounding')).toBeInTheDocument()
    expect(screen.queryByText('Rabbyte')).not.toBeInTheDocument()
  })

  it('offers no action chip without the way to run it', () => {
    renderHeader({ chips: [ROUTE, REVIEW] })
    expect(screen.getByTestId('chat-thread-header-route')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Review changes' })).not.toBeInTheDocument()
  })

  it('toggles the IDE shell only with a workspace and the way to open it', async () => {
    const onToggleIde = vi.fn()
    const { unmount } = renderHeader({ onToggleIde })
    await userEvent.click(screen.getByRole('button', { name: 'Open IDE shell' }))
    expect(onToggleIde).toHaveBeenCalledOnce()
    unmount()
    renderHeader({ onToggleIde, wsId: null })
    expect(screen.queryByRole('button', { name: 'Open IDE shell' })).not.toBeInTheDocument()
  })

  it('renames the chat from a double click on the title', async () => {
    renderHeader()
    await userEvent.dblClick(screen.getByText('Fix pricing rounding'))
    await userEvent.clear(screen.getByRole('textbox'))
    await userEvent.type(screen.getByRole('textbox'), 'Round prices{Enter}')
    expect(rename).toHaveBeenCalledWith('chat-1', 'Round prices')
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  it('marks itself as a handle for the IDE shell swipe', () => {
    renderHeader()
    expect(screen.getByRole('banner')).toHaveAttribute('data-swipe', 'handle')
  })

  it('hosts the slot the chat surface draws its switch into', () => {
    renderHeader()
    expect(screen.getByTestId('slot').textContent).toBe('mounted')
  })

  function renderInCorner(header: { close: boolean }) {
    windowHeader.setState({ inset: 38, height: 42, ...header })
    const controls = { moveWindow: vi.fn(), closeWindow: vi.fn() }
    render(
      <ChatHeaderSlotProvider>
        <ChatPaneHeader chatId="chat-1" wsId="ws-1" onToggleIde={vi.fn()} controls={controls} />
      </ChatHeaderSlotProvider>,
    )
    return controls
  }

  it('leaves the window button its room and drags the window from bare ground only', () => {
    const controls = renderInCorner({ close: false })
    const banner = screen.getByRole('banner')
    expect(banner).toHaveStyle({ height: '42px', paddingLeft: '38px' })
    fireEvent.mouseDown(banner, { button: 0 })
    fireEvent.mouseDown(screen.getByText('Fix pricing rounding'), { button: 0 })
    fireEvent.mouseDown(screen.getByRole('button', { name: 'Open IDE shell' }), { button: 0 })
    fireEvent.mouseDown(banner, { button: 2 })
    expect(controls.moveWindow).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('button', { name: 'Close window' })).not.toBeInTheDocument()
  })

  it('draws the close button itself where the window has none and closes the window', async () => {
    const controls = renderInCorner({ close: true })
    await userEvent.click(screen.getByRole('button', { name: 'Close window' }))
    expect(controls.closeWindow).toHaveBeenCalledOnce()
    expect(controls.moveWindow).not.toHaveBeenCalled()
  })

  it('keeps its own padding away from the window corner', () => {
    windowHeader.setState({ inset: 38, height: 42, close: true })
    renderHeader()
    expect(screen.getByRole('banner').getAttribute('style')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Close window' })).not.toBeInTheDocument()
  })
})

type ChipListener = (chips: SlotChip[]) => void

function fakeClient(initial: SlotChip[]) {
  let pushed = initial
  const listeners = new Set<ChipListener>()
  const onThreadChips = (listener: ChipListener) => {
    listeners.add(listener)
    return () => void listeners.delete(listener)
  }
  const push = (chips: SlotChip[]) => {
    pushed = chips
    listeners.forEach((listener) => listener(chips))
  }
  return { client: { threadChips: () => pushed, onThreadChips }, push }
}

describe('useThreadChips', () => {
  it('follows the chips the shell pushes', () => {
    const { client, push } = fakeClient([ROUTE])
    function Probe() {
      return <p>{useThreadChips(client).length}</p>
    }
    const { rerender } = render(<Probe />)
    expect(screen.getByText('1')).toBeInTheDocument()
    push([])
    rerender(<Probe />)
    expect(screen.getByText('0')).toBeInTheDocument()
  })
})
