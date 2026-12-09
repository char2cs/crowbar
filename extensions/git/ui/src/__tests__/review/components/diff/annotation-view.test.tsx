import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AnnotationView } from '@/review/components/diff/annotation-view'
import type { ReviewAnnotation } from '@/review/components/diff/review-annotation'
import type { ReviewThread } from '@/review/types/review-thread'

const DRAFT_ID = '__crowbar-draft-thread__'

function annotation(overrides: Partial<ReviewThread>): ReviewAnnotation {
  const thread: ReviewThread = {
    id: 't1',
    filePath: 'a.ts',
    lineNumber: 4,
    startLine: 4,
    endLine: 4,
    side: 'new',
    isResolved: false,
    messages: [
      { id: 'm1', author: 'ada', isAgent: false, body: 'hello', createdAt: '2026-01-01T00:00:00Z' },
    ],
    ...overrides,
  }
  return { side: 'additions', lineNumber: thread.lineNumber, metadata: thread }
}

function renderView(value: ReviewAnnotation) {
  const handlers = { onSubmitDraft: vi.fn(), onCancelDraft: vi.fn() }
  const actions = {
    reply: vi.fn(),
    resolve: vi.fn(),
    reopen: vi.fn(),
    edit: vi.fn(),
    removeMessage: vi.fn(),
    removeThread: vi.fn(),
  }
  render(<AnnotationView annotation={value} identity={null} actions={actions} {...handlers} />)
  return handlers
}

describe('AnnotationView', () => {
  it('shows an existing thread with its messages', () => {
    renderView(annotation({}))

    expect(screen.getByText('hello')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Resolve' })).toBeTruthy()
  })

  it.each([
    { startLine: 4, endLine: 4, side: 'new', title: 'Comment on line 4 of the new file' },
    { startLine: 2, endLine: 6, side: 'old', title: 'Comment on lines 2–6 of the original file' },
  ] as const)('opens a composer titled "$title" for a draft', (draft) => {
    const handlers = renderView(
      annotation({ ...draft, id: DRAFT_ID, messages: [], lineNumber: draft.endLine }),
    )

    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'nit' } })
    fireEvent.click(screen.getByRole('button', { name: 'Comment' }))
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(screen.getByText(draft.title)).toBeTruthy()
    expect(handlers.onSubmitDraft).toHaveBeenCalledWith('nit')
    expect(handlers.onCancelDraft).toHaveBeenCalledTimes(1)
  })
})
