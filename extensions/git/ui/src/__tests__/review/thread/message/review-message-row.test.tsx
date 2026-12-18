import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ReviewMessageRow } from '@/review/thread/message/review-message-row'
import type { ReviewMessage } from '@/review/thread/model/review-message'

const MESSAGE: ReviewMessage = {
  id: 'm1',
  author: 'ada',
  isAgent: false,
  body: 'use **strong** words',
  createdAt: '2026-01-01T00:00:00Z',
  avatarUrl: 'data:image/png;base64,AAAA',
}

const ME = { login: 'ada', displayName: 'Ada Lovelace', avatarUrl: '' }

function renderRow(overrides: Partial<Parameters<typeof ReviewMessageRow>[0]> = {}) {
  const handlers = {
    onStartEdit: vi.fn(),
    onRequestDelete: vi.fn(),
    onSubmitEdit: vi.fn(),
    onCancelEdit: vi.fn(),
  }
  render(
    <ReviewMessageRow
      message={MESSAGE}
      currentIdentity={ME}
      canEdit
      canDelete
      isEditing={false}
      {...handlers}
      {...overrides}
    />,
  )
  return handlers
}

afterEach(() => {
  Reflect.deleteProperty(navigator, 'clipboard')
})

describe('ReviewMessageRow', () => {
  it('shows the author with picture, login and the formatted body', () => {
    renderRow()

    expect(screen.getByText('Ada Lovelace')).toBeTruthy()
    expect(screen.getByText('@ada')).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Ada Lovelace' }).getAttribute('src')).toBe(
      MESSAGE.avatarUrl,
    )
    expect(screen.getByText('strong').tagName).toBe('STRONG')
  })

  it('marks agent messages and offers no actions without permissions', () => {
    renderRow({ message: { ...MESSAGE, isAgent: true }, canEdit: false, canDelete: false })

    expect(screen.getByText('agent')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Comment actions' })).toBeNull()
  })

  it('edits in place and reports the saved text', () => {
    const { onSubmitEdit } = renderRow({ isEditing: true })

    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'changed' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(onSubmitEdit).toHaveBeenCalledWith('changed')
    expect(screen.queryByRole('button', { name: 'Comment actions' })).toBeNull()
  })

  it.each([
    { clipboard: vi.fn().mockResolvedValue(undefined), note: 'Copied to clipboard' },
    {
      clipboard: vi.fn().mockRejectedValue(new Error('denied')),
      note: 'Could not copy to clipboard',
    },
  ])('copies the markdown and reports "$note"', async ({ clipboard, note }) => {
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText: clipboard },
      configurable: true,
    })
    renderRow()

    fireEvent.click(screen.getByRole('button', { name: 'Comment actions' }))
    fireEvent.click(screen.getByRole('menuitem', { name: 'Copy as Markdown' }))

    await waitFor(() => expect(screen.getByRole('status').textContent).toBe(note))
    expect(clipboard).toHaveBeenCalledWith(MESSAGE.body)
  })
})
