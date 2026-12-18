import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ConversationThreadHeader } from '@/review/thread/conversation/conversation-thread-header'
import type { ReviewThread } from '@/review/thread/model/review-thread'

function thread(overrides: Partial<ReviewThread>): ReviewThread {
  return {
    id: 't1',
    filePath: 'src/a.ts',
    lineNumber: 7,
    startLine: 7,
    endLine: 7,
    side: 'new',
    messages: [],
    isResolved: false,
    ...overrides,
  }
}

function renderHeader(value: ReviewThread, open = true) {
  const onToggle = vi.fn()
  const onJumpToLine = vi.fn()
  render(
    <ConversationThreadHeader
      thread={value}
      open={open}
      onToggle={onToggle}
      onJumpToLine={onJumpToLine}
    />,
  )
  return { onToggle, onJumpToLine }
}

describe('ConversationThreadHeader', () => {
  it('names a line thread by file and line and jumps to it', () => {
    const value = thread({})
    const { onJumpToLine } = renderHeader(value)

    fireEvent.click(screen.getByRole('button', { name: 'Jump to line' }))

    expect(screen.getByText('src/a.ts:7')).toBeTruthy()
    expect(onJumpToLine).toHaveBeenCalledWith(value)
  })

  it('shows a general thread without a jump and marks a resolved one', () => {
    renderHeader(thread({ filePath: '', isResolved: true }))

    expect(screen.getByText('General comment')).toBeTruthy()
    expect(screen.getByText('Resolved')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Jump to line' })).toBeNull()
  })

  it.each([
    { open: true, label: 'Collapse thread' },
    { open: false, label: 'Expand thread' },
  ])('offers "$label" while open=$open and toggles', ({ open, label }) => {
    const { onToggle } = renderHeader(thread({}), open)

    fireEvent.click(screen.getByRole('button', { name: label }))

    expect(onToggle).toHaveBeenCalledTimes(1)
  })
})
