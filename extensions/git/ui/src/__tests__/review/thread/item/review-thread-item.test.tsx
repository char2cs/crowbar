import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ReviewThreadItem } from '@/review/thread/item/review-thread-item'
import type { ReviewThread } from '@/review/thread/model/review-thread'

const THREAD: ReviewThread = {
  id: 't1',
  filePath: 'a.ts',
  lineNumber: 1,
  startLine: 1,
  endLine: 1,
  side: 'new',
  isResolved: false,
  messages: [
    { id: 'm1', author: 'ada', isAgent: false, body: 'root', createdAt: '2026-01-01T00:00:00Z' },
    { id: 'm2', author: 'ada', isAgent: false, body: 'reply', createdAt: '2026-01-01T00:00:00Z' },
  ],
}

function renderItem() {
  const handlers = {
    onReply: vi.fn().mockResolvedValue(undefined),
    onResolve: vi.fn().mockResolvedValue(undefined),
    onReopen: vi.fn().mockResolvedValue(undefined),
    onEditMessage: vi.fn().mockResolvedValue(undefined),
    onDeleteMessage: vi.fn().mockResolvedValue(undefined),
    onDeleteThread: vi.fn().mockResolvedValue(undefined),
  }
  render(
    <ReviewThreadItem
      thread={THREAD}
      currentIdentity={{ login: 'ada', displayName: 'Ada', avatarUrl: '' }}
      header={<span>header</span>}
      {...handlers}
    />,
  )
  return handlers
}

function chooseMenuItem(messageIndex: number, name: string): void {
  fireEvent.click(screen.getAllByRole('button', { name: 'Comment actions' })[messageIndex])
  fireEvent.click(screen.getByRole('menuitem', { name }))
}

describe('ReviewThreadItem', () => {
  it('shows the header, the messages and resolves the thread', async () => {
    const { onResolve } = renderItem()

    fireEvent.click(screen.getByRole('button', { name: 'Resolve' }))

    expect(screen.getByText('header')).toBeTruthy()
    expect(screen.getByText('root')).toBeTruthy()
    expect(screen.getByText('reply')).toBeTruthy()
    await waitFor(() => expect(onResolve).toHaveBeenCalledWith('t1'))
  })

  it.each([
    { messageIndex: 0, title: 'Delete this thread?', thread: 1, message: 0 },
    { messageIndex: 1, title: 'Delete this comment?', thread: 0, message: 1 },
  ])('confirms before deleting ($title)', async ({ messageIndex, title, thread, message }) => {
    const { onDeleteThread, onDeleteMessage } = renderItem()

    chooseMenuItem(messageIndex, 'Delete')
    expect(screen.getByRole('alertdialog', { name: title })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Delete' }))

    await waitFor(() => expect(onDeleteThread).toHaveBeenCalledTimes(thread))
    expect(onDeleteMessage).toHaveBeenCalledTimes(message)
    expect(screen.queryByRole('alertdialog')).toBeNull()
  })

  it('saves an edited message', async () => {
    const { onEditMessage } = renderItem()

    chooseMenuItem(1, 'Edit')
    fireEvent.change(screen.getByRole('textbox', { name: 'Leave a comment' }), {
      target: { value: 'better' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() => expect(onEditMessage).toHaveBeenCalledWith('t1', 'm2', 'better'))
  })
})
