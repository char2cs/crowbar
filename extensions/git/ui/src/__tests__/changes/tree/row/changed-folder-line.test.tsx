import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChangedFolderLine } from '@/changes/tree/row/changed-folder-line'

const FOLDER = { path: 'src', label: 'src/lib', folders: [], files: [], total: 2 }

describe('ChangedFolderLine', () => {
  it.each([true, false])('shows its tally, expansion %s, and folds by its path', (expanded) => {
    const onFold = vi.fn()
    render(
      <ChangedFolderLine
        row={{ kind: 'folder', path: 'src', depth: 0, folder: FOLDER, expanded }}
        viewed={1}
        onFold={onFold}
      />,
    )
    expect(screen.getByText('src/lib')).toBeTruthy()
    expect(screen.getByText('1/2')).toBeTruthy()
    expect(screen.getByRole('button').getAttribute('aria-expanded')).toBe(String(expanded))

    fireEvent.click(screen.getByRole('button'))

    expect(onFold).toHaveBeenCalledWith('src')
  })
})
