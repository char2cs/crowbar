import { describe, expect, it } from 'vitest'
import { computeStickyLayout } from '@/features/file-explorer/lib/sticky/file-tree-sticky-layout'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'

const rowHeight = 20
const rows: VisibleFileTreeRow[] = [
  { file: { name: 'src', path: '/r/src', isDir: true }, depth: 0, isExpanded: true },
  { file: { name: 'a.ts', path: '/r/src/a.ts', isDir: false }, depth: 1, isExpanded: false },
  { file: { name: 'b.ts', path: '/r/src/b.ts', isDir: false }, depth: 1, isExpanded: false },
]

const extent = (index: number) => ({
  index,
  start: index * rowHeight,
  size: rowHeight,
  end: (index + 1) * rowHeight,
})

const virtualizer = (indexes: number[], scrollOffset: number) =>
  ({
    getVirtualItems: () => indexes.map(extent),
    getTotalSize: () => rows.length * rowHeight,
    scrollOffset,
  }) as unknown as Parameters<typeof computeStickyLayout>[0]['rowVirtualizer']

const layoutFor = (indexes: number[], scrollOffset: number, searchBarOpen = false) =>
  computeStickyLayout({
    rowVirtualizer: virtualizer(indexes, scrollOffset),
    visibleRows: rows,
    rowHeight,
    searchBarOpen,
  })

describe('computeStickyLayout', () => {
  it.each([
    { name: 'the first row is on top', indexes: [0, 1, 2], offset: 0, pinned: [], padBottom: 0 },
    {
      name: 'rows are scrolled beneath their folder',
      indexes: [1, 2],
      offset: rowHeight,
      pinned: ['/r/src'],
      padBottom: 0,
    },
    {
      name: 'the offset is inside the first row',
      indexes: [0, 1, 2],
      offset: rowHeight - 1,
      pinned: [],
      padBottom: 0,
    },
    { name: 'there are no visible rows', indexes: [], offset: 0, pinned: [], padBottom: 0 },
    {
      name: 'rows lie below the window',
      indexes: [0],
      offset: 0,
      pinned: [],
      padBottom: 2 * rowHeight,
    },
  ])('pins and pads correctly when $name', ({ indexes, offset, pinned, padBottom }) => {
    const layout = layoutFor(indexes, offset)
    expect(layout.stickyAncestors.map((row) => row.file.path)).toEqual(pinned)
    expect(layout.paddingBottom).toBe(padBottom)
    expect(layout.visibleItems.map((item) => item.index)).toEqual(indexes)
  })

  it('sizes the pinned stack and the header offset for the stylesheet', () => {
    expect(layoutFor([1, 2], rowHeight, true).stickyStyle).toMatchObject({
      '--file-tree-sticky-stack-height': `${rowHeight}px`,
      '--file-tree-header-height': '32px',
    })
  })
})
