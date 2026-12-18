import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ConversationThreadCard } from '@/review/thread/conversation/conversation-thread-card'
import type { ThreadActions } from '@/review/thread/input/thread-actions'
import type { ReviewThread } from '@/review/thread/model/review-thread'

vi.mock('@/review/thread/conversation/review-thread-snippet', () => ({
  ReviewThreadSnippet: () => <div>snippet</div>,
}))

const FIRST_MESSAGE = {
  id: 'm1',
  author: 'ada',
  isAgent: false,
  body: 'please fix',
  createdAt: '2026-01-01T00:00:00Z',
}

function thread(overrides: Partial<ReviewThread>): ReviewThread {
  return {
    id: 't1',
    filePath: 'a.ts',
    lineNumber: 3,
    startLine: 3,
    endLine: 3,
    side: 'new',
    isResolved: false,
    messages: [FIRST_MESSAGE],
    ...overrides,
  }
}

function renderCard(value: ReviewThread) {
  const actions = {
    identity: null,
    reply: vi.fn(),
    resolve: vi.fn(),
    reopen: vi.fn(),
    edit: vi.fn(),
    removeMessage: vi.fn(),
    removeThread: vi.fn(),
  } as unknown as ThreadActions
  const onJumpToLine = vi.fn()
  render(
    <ConversationThreadCard
      thread={value}
      wsId="ws-1"
      actions={actions}
      onJumpToLine={onJumpToLine}
    />,
  )
  return onJumpToLine
}

describe('ConversationThreadCard', () => {
  it('shows an open file thread with its code and messages and jumps to its line', () => {
    const value = thread({})
    const onJumpToLine = renderCard(value)

    fireEvent.click(screen.getByRole('button', { name: 'Jump to line' }))

    expect(screen.getByText('snippet')).toBeTruthy()
    expect(screen.getByText('please fix')).toBeTruthy()
    expect(onJumpToLine).toHaveBeenCalledWith(value)
  })

  it('shows a general comment without code', () => {
    renderCard(thread({ filePath: '', lineNumber: 0 }))

    expect(screen.queryByText('snippet')).toBeNull()
    expect(screen.getByText('General comment')).toBeTruthy()
  })

  it.each([
    { isResolved: true, toggle: 'Expand thread', before: false, after: true, action: 'Reopen' },
    { isResolved: false, toggle: 'Collapse thread', before: true, after: false, action: null },
  ])(
    'with resolved=$isResolved the "$toggle" button flips the messages from $before to $after',
    ({ isResolved, toggle, before, after, action }) => {
      renderCard(thread({ isResolved }))
      expect(screen.queryByText('please fix') !== null).toBe(before)

      fireEvent.click(screen.getByRole('button', { name: toggle }))

      expect(screen.queryByText('please fix') !== null).toBe(after)
      if (action) expect(screen.getByRole('button', { name: action })).toBeTruthy()
    },
  )
})
