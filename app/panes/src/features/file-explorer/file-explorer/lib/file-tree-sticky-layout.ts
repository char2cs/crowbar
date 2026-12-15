import type React from 'react'
import {
  computeStickyScrollLayout,
  findTopVisibleItemIndex,
  getStickyAncestorRows,
} from '@/features/file-explorer/lib/visible-file-tree-rows'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/visible-file-tree-rows'
import type { useFileExplorerVisibleRows } from '../hooks/use-file-explorer-visible-rows'

const FILE_TREE_CONTAINER_INSET = 4
const FILE_TREE_HEADER_HEIGHT = 32

interface StickyLayoutInput {
  rowVirtualizer: ReturnType<typeof useFileExplorerVisibleRows>['rowVirtualizer']
  visibleRows: VisibleFileTreeRow[]
  rowHeight: number
  searchBarOpen: boolean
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
  const { paddingTop, visibleItems } = computeStickyScrollLayout(
    items,
    markerIndex,
    stickyAncestors.length,
    rowHeight,
    FILE_TREE_CONTAINER_INSET,
  )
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
