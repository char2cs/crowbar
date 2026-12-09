import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ConversationThreadCard } from '@/review/components/conversation-thread-card'
import type { ThreadActions } from '@/review/components/thread-actions'
import type { ReviewThread } from '@/review/types/review-thread'

vi.mock('@/review/components/review-thread-snippet', () => ({
  ReviewThreadSnippet: () => <div>snippet</div>,
}))

function thread(overrides: Partial<ReviewThread>): ReviewThread {
  return {
    id: 't1',
    filePath: 'a.ts',
    lineNumber: 3,
    startLine: 3,
    endLine: 3,
    side: 'new',
    isResolved: false,
    messages: [
      {
        id: 'm1',
        author: 'ada',
        isAgent: false,
        body: 'please fix',
        createdAt: '2026-01-01T00:00:00Z',
      },
    ],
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

  it('folds a resolved thread to its header and opens it on demand', () => {
    renderCard(thread({ isResolved: true }))
    expect(screen.queryByText('please fix')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Expand thread' }))

    expect(screen.getByText('please fix')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Reopen' })).toBeTruthy()
  })

  it('folds an open thread when its header is collapsed', () => {
    renderCard(thread({}))

    fireEvent.click(screen.getByRole('button', { name: 'Collapse thread' }))

    expect(screen.queryByText('please fix')).toBeNull()
  })
})
