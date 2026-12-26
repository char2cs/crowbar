import { useMemo, type ComponentProps } from 'react'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import { FILE_TREE_DENSITY_CONFIG } from '@/features/file-explorer/lib/row/file-tree-density'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { useFileExplorerVisibleRows } from '@/features/file-explorer/hooks/tree/use-file-explorer-visible-rows'
import { computeGuideTargets } from '@/features/file-explorer/lib/sticky/file-tree-guide-targets'
import { computeStickyLayout } from '@/features/file-explorer/lib/sticky/file-tree-sticky-layout'
import { FileExplorerStickyAncestors } from './file-explorer-sticky-ancestors'
import { FileExplorerTreeItem } from './file-explorer-tree-item'

export const getFileTreeRowId = (path: string) =>
  `file-tree-row-${path.replace(/[^a-zA-Z0-9_-]/g, '_')}`

type ItemProps = ComponentProps<typeof FileExplorerTreeItem>

interface FileExplorerTreeRowsProps {
  visibleRows: VisibleFileTreeRow[]
  rowVirtualizer: ReturnType<typeof useFileExplorerVisibleRows>['rowVirtualizer']
  activePath?: string
  highlightedPath?: string
  searchBarOpen: boolean
  searchQuery?: string
  matchedPaths: ReadonlySet<string>
  item: Pick<
    ItemProps,
    | 'dragOverPath'
    | 'isDragging'
    | 'editingValue'
    | 'onEditingValueChange'
    | 'onKeyDown'
    | 'onBlur'
    | 'fileFeedback'
  >
}

interface TreeRowItemProps {
  visibleRows: VisibleFileTreeRow[]
  index: number
  guideTargets: ItemProps['guideTargets']
  indentSize: number
  rowHeight: number
  isActive: boolean
  isSearchMatch: boolean
  searchQuery?: string
  item: FileExplorerTreeRowsProps['item']
}

function TreeRowItem({
  visibleRows,
  index,
  guideTargets,
  indentSize,
  rowHeight,
  isActive,
  isSearchMatch,
  searchQuery,
  item,
}: TreeRowItemProps) {
  const row = visibleRows[index]
  return (
    <FileExplorerTreeItem
      {...item}
      file={row.file}
      depth={row.depth}
      displayName={row.displayName}
      guideTargets={guideTargets}
      previousDepth={visibleRows[index - 1]?.depth ?? 0}
      nextDepth={visibleRows[index + 1]?.depth ?? 0}
      indentSize={indentSize}
      rowHeight={rowHeight}
      rowState={{ expanded: row.isExpanded, active: isActive, searchMatch: isSearchMatch }}
      rowId={getFileTreeRowId(row.file.path)}
      searchQuery={searchQuery}
    />
  )
}

export function FileExplorerTreeRows({
  visibleRows,
  rowVirtualizer,
  activePath,
  highlightedPath,
  searchBarOpen,
  searchQuery,
  matchedPaths,
  item,
}: FileExplorerTreeRowsProps) {
  const fileTreeDensity = useSettingsStore((s) => s.settings.fileTreeDensity)
  const indentSize = useSettingsStore((s) => s.settings.fileTreeIndentSize)
  const rowHeight = FILE_TREE_DENSITY_CONFIG[fileTreeDensity].rowHeight
  const guideTargets = useMemo(
    () => computeGuideTargets(visibleRows, activePath),
    [visibleRows, activePath],
  )
  const layout = computeStickyLayout({ rowVirtualizer, visibleRows, rowHeight, searchBarOpen })

  return (
    <>
      {layout.stickyAncestors.length > 0 ? (
        <FileExplorerStickyAncestors
          ancestors={layout.stickyAncestors}
          style={layout.stickyStyle}
          containerInset={layout.containerInset}
          indentSize={indentSize}
          rowHeight={rowHeight}
        />
      ) : null}
      <div style={{ height: layout.paddingTop }} />
      {layout.visibleItems.map((vi) => (
        <TreeRowItem
          key={visibleRows[vi.index].file.path}
          visibleRows={visibleRows}
          index={vi.index}
          guideTargets={guideTargets[vi.index] ?? []}
          indentSize={indentSize}
          rowHeight={rowHeight}
          isActive={highlightedPath === visibleRows[vi.index].file.path}
          isSearchMatch={matchedPaths.has(visibleRows[vi.index].file.path)}
          searchQuery={searchQuery}
          item={item}
        />
      ))}
      <div style={{ height: layout.paddingBottom }} />
    </>
  )
}
