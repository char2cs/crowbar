import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  ChatHeaderSlotProvider,
  useChatHeaderSlotElement,
} from '@/features/agent/hooks/chat-header-slot'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'
import type { SlotChip } from '@/sdk/slot-chip'

const header = vi.hoisted(() => ({ model: null as unknown }))
const rename = vi.hoisted(() => vi.fn())

vi.mock('@/features/tabs/hooks/use-chat-branch-header-model', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useChatBranchHeaderModel: () => header.model,
}))

vi.mock('@/components/sidebar/lib/row-actions', () => ({ performRenameChat: rename }))

const { ChatPaneHeader, useThreadChips } = await import('@/entries/chat-pane-header')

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
    isThread: false,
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
    expect(screen.getByTestId('chat-branch-header-route')).toHaveTextContent('shop/main')
    expect(screen.queryByText('Rabbyte')).not.toBeInTheDocument()
  })

  it('draws an action chip with its icon and tones, and runs its action', async () => {
    const onChip = vi.fn()
    renderHeader({ chips: [REVIEW], onChip })
    const review = screen.getByRole('button', { name: 'Review changes' })
    expect(review).toHaveTextContent('+1k-2')
    expect(review.querySelector('svg')).not.toBeNull()
    await userEvent.click(review)
    expect(onChip).toHaveBeenCalledExactlyOnceWith('git.openReview')
  })

  it('draws an action chip without an icon it does not know', () => {
    renderHeader({ chips: [{ ...REVIEW, icon: 'sparkle' }], onChip: vi.fn() })
    expect(screen.getByRole('button', { name: 'Review changes' }).querySelector('svg')).toBeNull()
  })

  it('labels an action chip by its text when it has no tooltip', () => {
    renderHeader({ chips: [{ ...REVIEW, tooltip: undefined }], onChip: vi.fn() })
    expect(screen.getByRole('button', { name: '+1k-2' })).toBeInTheDocument()
  })

  it('leaves only the title and the project when the extension is off', () => {
    renderHeader({ chips: [], onChip: vi.fn() })
    expect(screen.queryByTestId('chat-branch-header-route')).not.toBeInTheDocument()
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
    expect(screen.getByTestId('chat-branch-header-route')).toBeInTheDocument()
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

describe('useThreadChips', () => {
  it('follows the chips the shell pushes', () => {
    let pushed = [ROUTE]
    const listeners = new Set<(chips: SlotChip[]) => void>()
    const client = {
      threadChips: () => pushed,
      onThreadChips: (listener: (chips: SlotChip[]) => void) => {
        listeners.add(listener)
        return () => void listeners.delete(listener)
      },
    }
    function Probe() {
      return <p>{useThreadChips(client).length}</p>
    }
    const { rerender } = render(<Probe />)
    expect(screen.getByText('1')).toBeInTheDocument()
    pushed = []
    listeners.forEach((listener) => listener(pushed))
    rerender(<Probe />)
    expect(screen.getByText('0')).toBeInTheDocument()
  })
})
