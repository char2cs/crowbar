import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { seedRepos } from '@/__tests__/__fixtures__/sidebar-entities'
import { WorkspaceBranchIcon } from '@/components/layout/workspace-branch-icon'
import type { Repo, WorkspaceStatus } from '@/core/entities/repo-types'
import {
  ChatHeaderSlotProvider,
  useChatHeaderSlotElement,
} from '@/features/agent/hooks/chat-header-slot'
import type { ChatHeaderModel } from '@/features/tabs/hooks/use-chat-branch-header-model'
import { windowHeader } from '@/entries/follow-window-header'

const header = vi.hoisted(() => ({ model: null as unknown }))
const rename = vi.hoisted(() => vi.fn())

vi.mock('@/features/tabs/hooks/use-chat-branch-header-model', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useChatBranchHeaderModel: () => header.model,
}))

vi.mock('@/components/sidebar/lib/row-actions', () => ({ performRenameChat: rename }))

const { ChatPaneHeader } = await import('@/entries/chat-pane-header')

function branchModel(added: number, deleted: number): ChatHeaderModel {
  return {
    title: 'Fix pricing rounding',
    working: false,
    isThread: false,
    lead: { kind: 'repo', repo: { name: 'shop', avatarLabel: 'S', avatarColor: 'blue' } },
    route: { kind: 'branch', repoName: 'shop', branch: 'main', added, deleted },
  }
}

function SlotProbe() {
  const slot = useChatHeaderSlotElement()
  return <div data-testid="slot">{slot ? 'mounted' : 'none'}</div>
}

function renderHeader(onOpenReview = vi.fn(), onToggleIde = vi.fn(), wsId: string | null = 'ws-1') {
  return render(
    <ChatHeaderSlotProvider>
      <ChatPaneHeader
        chatId="chat-1"
        wsId={wsId}
        onOpenReview={onOpenReview}
        onToggleIde={onToggleIde}
      />
      <SlotProbe />
    </ChatHeaderSlotProvider>,
  )
}

function seedStatus(status: WorkspaceStatus) {
  const workspaces = [{ id: 'ws-1', branch: 'main', status, age: '' }]
  seedRepos([{ id: 'repo-1', name: 'shop', workspaces } as unknown as Repo])
}

beforeEach(() => {
  windowHeader.setState(windowHeader.getInitialState(), true)
  seedStatus('new')
  header.model = branchModel(34, 2)
  rename.mockReset()
})

describe('ChatPaneHeader', () => {
  it('names the chat and its route, with no logo', () => {
    renderHeader()
    expect(screen.getByText('Fix pricing rounding')).toBeInTheDocument()
    expect(screen.getByTestId('chat-branch-header-route')).toHaveTextContent('shop/main')
    expect(screen.queryByTestId('chat-branch-header-repo-icon')).not.toBeInTheDocument()
  })

  it('names the project as the route of a project chat', () => {
    header.model = { ...branchModel(0, 0), route: { kind: 'project', name: 'Rabbyte' } }
    renderHeader()
    expect(screen.getByText('Rabbyte')).toBeInTheDocument()
  })

  it('opens the review from the change counts and toggles the IDE shell', async () => {
    const onOpenReview = vi.fn()
    const onToggleIde = vi.fn()
    header.model = branchModel(1234, 2)
    renderHeader(onOpenReview, onToggleIde)
    const review = screen.getByRole('button', { name: 'Review changes' })
    expect(review).toHaveTextContent('+1k-2')
    await userEvent.click(review)
    await userEvent.click(screen.getByRole('button', { name: 'Open IDE shell' }))
    expect(onOpenReview).toHaveBeenCalledOnce()
    expect(onToggleIde).toHaveBeenCalledOnce()
  })

  it.each(['pr-open', 'pr-merged', 'pr-closed', 'pr-conflicts'] as const)(
    'carries the %s state on the review chip, even with no line counts',
    (status) => {
      seedStatus(status)
      header.model = branchModel(0, 0)
      renderHeader()
      const glyph = render(<WorkspaceBranchIcon status={status} size="size-3" />).container
      const review = screen.getByRole('button', { name: 'Review changes' })
      expect(review.innerHTML).toBe(glyph.innerHTML)
    },
  )

  it('keeps one glyph for changes that have no pull request', () => {
    renderHeader()
    const branch = render(<WorkspaceBranchIcon status="new" size="size-3" />).container
    const review = screen.getByRole('button', { name: 'Review changes' })
    expect(review.querySelector('svg')).not.toBeNull()
    expect(review.innerHTML).not.toContain(branch.innerHTML)
  })

  it.each([
    ['offers no review chip when nothing changed', branchModel(0, 0), 'ws-1', 'Review changes'],
    [
      'offers no review chip to a project chat',
      { ...branchModel(0, 0), route: { kind: 'project' as const, name: 'Rabbyte' } },
      'ws-1',
      'Review changes',
    ],
    ['offers no IDE shell without a workspace', branchModel(34, 2), null, 'Open IDE shell'],
  ])('%s', (_name, model, wsId, button) => {
    header.model = model
    renderHeader(vi.fn(), vi.fn(), wsId)
    expect(screen.queryByRole('button', { name: button })).not.toBeInTheDocument()
  })

  it('offers neither the review nor the IDE shell without the way to open them', () => {
    render(<ChatPaneHeader chatId="chat-1" wsId="ws-1" />)
    expect(screen.getByText('Fix pricing rounding')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Review changes' })).not.toBeInTheDocument()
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

  function renderInCorner(close: boolean) {
    windowHeader.setState({ inset: 38, height: 42, close })
    const controls = { moveWindow: vi.fn(), closeWindow: vi.fn() }
    render(
      <ChatHeaderSlotProvider>
        <ChatPaneHeader chatId="chat-1" wsId="ws-1" onToggleIde={vi.fn()} controls={controls} />
      </ChatHeaderSlotProvider>,
    )
    return controls
  }

  it('leaves the window button its room and drags the window from bare ground only', () => {
    const controls = renderInCorner(false)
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
    const controls = renderInCorner(true)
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
