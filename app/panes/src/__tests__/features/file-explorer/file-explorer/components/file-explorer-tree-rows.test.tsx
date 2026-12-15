import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  FileExplorerTreeRows,
  getFileTreeRowId,
} from '@/features/file-explorer/file-explorer/components/file-explorer-tree-rows'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/visible-file-tree-rows'

const rows: VisibleFileTreeRow[] = [
  { file: { name: 'src', path: '/r/src', isDir: true }, depth: 0, isExpanded: true },
  { file: { name: 'a.ts', path: '/r/src/a.ts', isDir: false }, depth: 1, isExpanded: false },
  { file: { name: 'b.ts', path: '/r/src/b.ts', isDir: false }, depth: 1, isExpanded: false },
]

const rowHeight = 24
const virtualizer = {
  getVirtualItems: () =>
    rows.map((_, index) => ({
      index,
      start: index * rowHeight,
      size: rowHeight,
      end: (index + 1) * rowHeight,
    })),
  getTotalSize: () => rows.length * rowHeight,
  scrollOffset: 0,
} as unknown as Parameters<typeof FileExplorerTreeRows>[0]['rowVirtualizer']

const item = {
  dragOverPath: null,
  isDragging: false,
  editingValue: '',
  onEditingValueChange: () => undefined,
  onKeyDown: () => undefined,
  onBlur: () => undefined,
}

function renderRows(highlightedPath?: string) {
  render(
    <FileExplorerTreeRows
      visibleRows={rows}
      rowVirtualizer={virtualizer}
      highlightedPath={highlightedPath}
      searchBarOpen={false}
      matchedPaths={new Set()}
      item={item}
    />,
  )
}

describe('FileExplorerTreeRows', () => {
  it('draws every visible row with its path-derived id', () => {
    renderRows()
    expect(screen.getAllByRole('treeitem').map((row) => row.getAttribute('id'))).toEqual(
      rows.map((row) => getFileTreeRowId(row.file.path)),
    )
  })

  it('selects only the highlighted row', () => {
    renderRows('/r/src/b.ts')
    const selected = screen
      .getAllByRole('treeitem')
      .filter((row) => row.getAttribute('aria-selected') === 'true')
    expect(selected.map((row) => row.getAttribute('data-file-path'))).toEqual(['/r/src/b.ts'])
  })
})

describe('getFileTreeRowId', () => {
  it.each([
    { path: 'a.ts', id: 'file-tree-row-a_ts' },
    { path: '/r/src/a-b.ts', id: 'file-tree-row-_r_src_a-b_ts' },
  ])('turns $path into $id', ({ path, id }) => {
    expect(getFileTreeRowId(path)).toBe(id)
  })
})
