import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileExplorerSearchHeader } from '@/features/file-explorer/file-explorer/components/file-explorer-search-header'
import type { TreeSearch } from '@/features/file-explorer/file-explorer/hooks/use-tree-search'

const search = {
  query: '',
  setQuery: vi.fn(),
  inputRef: { current: null },
} as unknown as TreeSearch

describe('FileExplorerSearchHeader', () => {
  it('offers the filter box and the filter menu', () => {
    render(<FileExplorerSearchHeader search={search} onNavigateMatch={vi.fn()} onClose={vi.fn()} />)
    expect(screen.getByLabelText('Filter files in tree')).toBeInTheDocument()
    expect(screen.getByRole('button')).toBeInTheDocument()
  })

  it('keeps clicks inside the header from reaching the tree', () => {
    const outer = vi.fn()
    render(
      <div onClick={outer}>
        <FileExplorerSearchHeader search={search} onNavigateMatch={vi.fn()} onClose={vi.fn()} />
      </div>,
    )
    fireEvent.click(screen.getByLabelText('Filter files in tree'))
    expect(outer).not.toHaveBeenCalled()
  })
})
