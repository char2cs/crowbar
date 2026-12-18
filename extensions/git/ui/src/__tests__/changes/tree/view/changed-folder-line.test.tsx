import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChangedFolderLine } from '@/changes/tree/view/changed-folder-line'
import type { ChangedFolderRow } from '@/changes/tree/model/changed-folder-row'

function row(overrides: Partial<ChangedFolderRow> = {}): ChangedFolderRow {
  return {
    kind: 'folder',
    path: 'src',
    label: 'src/lib',
    depth: 0,
    expanded: true,
    marks: [
      { path: 'src/lib/a.ts', signature: 's' },
      { path: 'src/lib/b.ts', signature: 's' },
    ],
    viewed: 1,
    ...overrides,
  }
}

describe('ChangedFolderLine', () => {
  it.each([true, false])('shows its label, viewed tally and expansion %s', (expanded) => {
    render(<ChangedFolderLine row={row({ expanded })} onFold={vi.fn()} />)
    expect(screen.getByText('src/lib')).toBeTruthy()
    expect(screen.getByText('1/2')).toBeTruthy()
    expect(screen.getByRole('button').getAttribute('aria-expanded')).toBe(String(expanded))
  })

  it('folds by its own path when clicked', () => {
    const onFold = vi.fn()
    render(<ChangedFolderLine row={row()} onFold={onFold} />)
    fireEvent.click(screen.getByRole('button'))
    expect(onFold).toHaveBeenCalledWith('src')
  })
})
