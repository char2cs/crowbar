import type React from 'react'
import type { useFileExplorerVisibleRows } from '@/features/file-explorer/hooks/tree/use-file-explorer-visible-rows'
import { getGuideAncestorRows } from './file-tree-guide-targets'
import type { StickyScrollLayout } from './sticky-scroll-layout'
import type { VirtualRowExtent } from '../row/virtual-row-extent'
import type { VisibleFileTreeRow } from '../row/visible-file-tree-row'

const FILE_TREE_CONTAINER_INSET = 4
const FILE_TREE_HEADER_HEIGHT = 32

interface StickyLayoutInput {
  rowVirtualizer: ReturnType<typeof useFileExplorerVisibleRows>['rowVirtualizer']
  visibleRows: VisibleFileTreeRow[]
  rowHeight: number
  searchBarOpen: boolean
}

interface StickyScrollLayoutInput {
  items: readonly VirtualRowExtent[]
  stickyMarkerIndex: number
  stickyAncestorCount: number
  rowHeight: number
  containerInset: number
}

function findTopVisibleItemIndex(items: readonly VirtualRowExtent[], scrollOffset: number): number {
  const topItem =
    items.find((item) => item.start + item.size > scrollOffset) ?? items[items.length - 1]
  return topItem ? topItem.index : -1
}

function getStickyAncestorRows(
  rows: readonly VisibleFileTreeRow[],
  firstVisibleIndex: number,
): VisibleFileTreeRow[] {
  return getGuideAncestorRows(rows, firstVisibleIndex).filter(
    (row): row is VisibleFileTreeRow => row !== null,
  )
}

function computeStickyScrollLayout({
  items,
  stickyMarkerIndex,
  stickyAncestorCount,
  rowHeight,
  containerInset,
}: StickyScrollLayoutInput): StickyScrollLayout {
  const stickyStackHeight = stickyAncestorCount * rowHeight
  const markerItem =
    stickyAncestorCount > 0 ? items.find((item) => item.index === stickyMarkerIndex) : undefined

  if (!markerItem) {
    return { paddingTop: items.length ? items[0].start : 0, visibleItems: items }
  }

  return {
    paddingTop: markerItem.start + stickyStackHeight + containerInset,
    visibleItems: items.filter((item) => item.index >= stickyMarkerIndex),
  }
}

export function computeStickyLayout({
  rowVirtualizer,
  visibleRows,
  rowHeight,
  searchBarOpen,
}: StickyLayoutInput) {
  const items = rowVirtualizer.getVirtualItems()
  const lastItem = items[items.length - 1]
  const paddingBottom = lastItem ? rowVirtualizer.getTotalSize() - lastItem.end : 0
  const markerIndex = findTopVisibleItemIndex(items, rowVirtualizer.scrollOffset ?? 0)
  const stickyAncestors = markerIndex >= 0 ? getStickyAncestorRows(visibleRows, markerIndex) : []
  const { paddingTop, visibleItems } = computeStickyScrollLayout({
    items,
    stickyMarkerIndex: markerIndex,
    stickyAncestorCount: stickyAncestors.length,
    rowHeight,
    containerInset: FILE_TREE_CONTAINER_INSET,
  })
  const stickyStyle = {
    '--file-tree-container-inset': `${FILE_TREE_CONTAINER_INSET}px`,
    '--file-tree-header-height': `${searchBarOpen ? FILE_TREE_HEADER_HEIGHT : 0}px`,
    '--file-tree-sticky-stack-height': `${stickyAncestors.length * rowHeight}px`,
  } as React.CSSProperties
  return {
    stickyAncestors,
    stickyStyle,
    containerInset: FILE_TREE_CONTAINER_INSET,
    paddingTop,
    paddingBottom,
    visibleItems,
  }
}
