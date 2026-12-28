import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { FileHeader } from '@/review/header/file-header'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { placeholderDiff } from '@/review/placeholder/placeholder-diff'
import type { ReviewThread } from '@/review/thread/review-thread'

const PART = { offset: 9, lines: 9, oldStart: 40, newStart: 61, context: 1, added: 5, removed: 4 }

function show(piece: ReviewPiece, over: Partial<Parameters<typeof FileHeader>[0]> = {}) {
  const actions = { toggleViewed: vi.fn(), reveal: vi.fn(), retry: vi.fn() }
  const diff = placeholderDiff(piece)
  const props = { piece, diff, threads: [], state: undefined, actions, ...over }
  const { container } = render(<FileHeader {...props} />)
  return { actions, container }
}

describe('FileHeader', () => {
  it.each([
    { status: 'modified', letter: 'M' },
    { status: 'untracked', letter: 'A' },
    { status: 'deleted', letter: 'D' },
  ] as const)('marks a $status file with $letter', ({ status, letter }) => {
    show(onePiece(listed('src/a.ts', { status, additions: 3, deletions: 0 })))

    expect(screen.getByTitle(status).textContent).toBe(letter)
    expect(screen.getByText('src/a.ts')).toBeTruthy()
    expect(screen.getByText('+3')).toBeTruthy()
    expect(screen.queryByText('-0')).toBeNull()
    expect(screen.queryByText(/^Part/)).toBeNull()
  })

  it('names both paths of a renamed file', () => {
    const { container } = show(
      onePiece(listed('b.ts', { status: 'renamed', oldPath: 'a.ts', additions: 0, deletions: 1 })),
    )
    expect(container.textContent).toContain('a.ts → b.ts')
    expect(screen.getByTitle('a.ts → b.ts')).toBeTruthy()
  })

  it('says which part of a long file it heads and counts the whole file', () => {
    show(partPiece(PART, 2, { additions: 900, deletions: 800 }))

    expect(screen.getByText('Part 2 of 3, from line 61')).toBeTruthy()
    expect(screen.getByText('+900')).toBeTruthy()
    expect(screen.getByText('-800')).toBeTruthy()
  })

  it('counts the shown lines of a new file, whose lines the list does not count', () => {
    const piece = onePiece(listed('new.ts', { status: 'untracked', additions: 0, deletions: 0 }))
    const hunks = [{ oldStart: 0, oldLines: 0, newStart: 1, newLines: 7 }]
    const diff = placeholderDiff({ ...piece, file: { ...piece.file, hunks } })

    show(piece, { diff })

    expect(screen.getByText('+7')).toBeTruthy()
  })

  it('has the viewed toggle, the comments and the way to load a diff again', () => {
    const thread = { lineNumber: 8, side: 'old' } as ReviewThread
    const piece = onePiece(listed('a.ts'))
    const { actions } = show(piece, { threads: [thread, thread], state: 'failed' })

    fireEvent.click(screen.getByRole('checkbox', { name: 'Viewed' }))
    fireEvent.click(screen.getByRole('button', { name: '2 comments' }))
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))

    expect(actions.toggleViewed).toHaveBeenCalledWith(piece)
    expect(actions.reveal).toHaveBeenCalledWith({ path: 'a.ts', line: { number: 8, side: 'old' } })
    expect(actions.retry).toHaveBeenCalledWith(piece.id)
  })
})
