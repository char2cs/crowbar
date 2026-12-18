import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ThreadMessages } from '@/review/thread/item/thread-messages'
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
    { id: 'm1', author: 'ada', isAgent: false, body: 'first', createdAt: '2026-01-01T00:00:00Z' },
    {
      id: 'm2',
      author: 'grace',
      isAgent: false,
      body: 'second',
      createdAt: '2026-01-01T00:00:00Z',
    },
  ],
}

function renderMessages() {
  const onRequestDelete = vi.fn()
  render(
    <ThreadMessages
      thread={THREAD}
      currentIdentity={{ login: 'ada', displayName: 'Ada', avatarUrl: '' }}
      editingId={null}
      canEditMessages
      canDeleteMessages
      canDeleteThread
      onStartEdit={vi.fn()}
      onRequestDelete={onRequestDelete}
      onSubmitEdit={vi.fn()}
      onCancelEdit={vi.fn()}
    />,
  )
  return onRequestDelete
}

function menuItems(index: number): string[] {
  fireEvent.click(screen.getAllByRole('button', { name: 'Comment actions' })[index])
  return within(screen.getByRole('menu'))
    .getAllByRole('menuitem')
    .map((item) => item.textContent ?? '')
}

describe('ThreadMessages', () => {
  it('lets the viewer edit only their own messages', () => {
    renderMessages()

    expect(menuItems(0)).toEqual(['Edit', 'Copy as Markdown', 'Delete'])
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(menuItems(1)).toEqual(['Copy as Markdown', 'Delete'])
  })

  it.each([
    { index: 0, expected: { messageId: 'm1', isRoot: true } },
    { index: 1, expected: { messageId: 'm2', isRoot: false } },
  ])('asks to delete message $expected.messageId', ({ index, expected }) => {
    const onRequestDelete = renderMessages()
    menuItems(index)

    fireEvent.click(screen.getByRole('menuitem', { name: 'Delete' }))

    expect(onRequestDelete).toHaveBeenCalledWith(expected)
  })
})
