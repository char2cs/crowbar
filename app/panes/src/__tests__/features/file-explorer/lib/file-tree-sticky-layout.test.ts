import { describe, expect, it } from 'vitest'
import {
  computeStickyLayout,
  computeStickyScrollLayout,
  findTopVisibleItemIndex,
  getStickyAncestorRows,
} from '@/features/file-explorer/lib/file-tree-sticky-layout'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/visible-file-tree-row'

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

describe('getStickyAncestorRows', () => {
  it('finds the full sticky ancestor stack for a visible descendant', () => {
    expect(getStickyAncestorRows(rows, 2).map((row) => row.file.path)).toEqual(['/r/src'])
  })

  it('has no stack for a top-level row', () => {
    expect(getStickyAncestorRows(rows, 0)).toEqual([])
  })
})

describe('findTopVisibleItemIndex', () => {
  const items = [
    { index: 5, start: 0, size: 24 },
    { index: 6, start: 24, size: 24 },
    { index: 7, start: 48, size: 24 },
  ]
  const uneven = [
    { index: 0, start: 0, size: 40 },
    { index: 1, start: 40, size: 24 },
    { index: 2, start: 64, size: 24 },
  ]

  it.each([
    { name: 'the offset is at the first row', list: items, offset: 0, expected: 5 },
    { name: 'the offset is inside the first row', list: items, offset: 23, expected: 5 },
    { name: 'the offset is at the second row', list: items, offset: 24, expected: 6 },
    { name: 'the offset is inside the second row', list: items, offset: 47, expected: 6 },
    { name: 'the offset is at the third row', list: items, offset: 48, expected: 7 },
    { name: 'a taller row shifts every index after it', list: uneven, offset: 30, expected: 0 },
    { name: 'the offset enters the row after a tall one', list: uneven, offset: 41, expected: 1 },
    { name: 'the offset is past every item', list: items, offset: 1000, expected: 7 },
    { name: 'the list is empty', list: [], offset: 0, expected: -1 },
  ])('finds the top item when $name', ({ list, offset, expected }) => {
    expect(findTopVisibleItemIndex(list, offset)).toBe(expected)
  })
})

describe('computeStickyScrollLayout', () => {
  const items = [
    { index: 5, start: 0, size: 24 },
    { index: 6, start: 24, size: 24 },
    { index: 7, start: 48, size: 24 },
    { index: 8, start: 72, size: 24 },
  ]
  const layout = (list: typeof items, stickyMarkerIndex: number, stickyAncestorCount: number) =>
    computeStickyScrollLayout({
      items: list,
      stickyMarkerIndex,
      stickyAncestorCount,
      rowHeight: 24,
      containerInset: 4,
    })

  it.each([
    {
      name: 'there are no sticky ancestors',
      list: items,
      marker: 6,
      count: 0,
      top: 0,
      indexes: [5, 6, 7, 8],
    },
    { name: 'the item list is empty', list: [], marker: -1, count: 0, top: 0, indexes: [] },
    {
      name: 'the marker row follows one pinned ancestor',
      list: items,
      marker: 6,
      count: 1,
      top: 52,
      indexes: [6, 7, 8],
    },
    {
      name: 'the marker row follows two pinned ancestors',
      list: items,
      marker: 6,
      count: 2,
      top: 76,
      indexes: [6, 7, 8],
    },
    {
      name: 'the marker index is not among the items',
      list: items,
      marker: 999,
      count: 1,
      top: 0,
      indexes: [5, 6, 7, 8],
    },
  ])('lays out the scroll when $name', ({ list, marker, count, top, indexes }) => {
    const result = layout(list, marker, count)

    expect(result.paddingTop).toBe(top)
    expect(result.visibleItems.map((item) => item.index)).toEqual(indexes)
  })
})
