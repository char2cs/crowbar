import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/entries/chat-pane/chat-pane-header.test.tsx
import { useChatHeaderSlotElement } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import type { ChatHeaderModel } from '@/features/tabs/hooks/header/chat-header-model'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'
=======
import { useChatHeaderSlotElement } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import type { ChatHeaderModel } from '@/features/tabs/hooks/header/chat-header-model'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/entries/chat-pane-header.test.tsx

const header = vi.hoisted(() => ({ model: null as unknown }))
const rename = vi.hoisted(() => vi.fn())

vi.mock('@/features/tabs/hooks/header/use-chat-thread-header-model', async (importOriginal) => ({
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
  onChip?: (action: string) => void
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

  it('draws an action chip with its tones, and runs its action', async () => {
    const onChip = vi.fn()
    renderHeader({ chips: [REVIEW], onChip })
    const review = screen.getByRole('button', { name: 'Review changes' })
    expect(review).toHaveTextContent('+1k-2')
    await userEvent.click(review)
    expect(onChip).toHaveBeenCalledExactlyOnceWith('git.openReview')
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
