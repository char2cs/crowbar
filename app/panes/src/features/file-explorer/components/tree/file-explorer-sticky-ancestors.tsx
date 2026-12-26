import type React from 'react'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import {
  SIDEBAR_FILE_ROW_BASE_INDENT,
  SIDEBAR_FILE_ROW_ICON_SIZE,
  SidebarFileRow,
} from '@/components/sidebar/row/sidebar-file-row'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { DirectoryChevron } from '../directory-chevron'

interface StickyAncestorRowProps {
  ancestor: VisibleFileTreeRow
  containerInset: number
  indentSize: number
  rowHeight: number
}

function StickyAncestorRow({
  ancestor,
  containerInset,
  indentSize,
  rowHeight,
}: StickyAncestorRowProps) {
  const { file } = ancestor
  return (
    <SidebarFileRow
      data-file-path={file.path}
      data-is-dir={file.isDir}
      data-path={file.path}
      data-depth={ancestor.depth}
      depth={ancestor.depth}
      indentSize={indentSize}
      baseIndent={SIDEBAR_FILE_ROW_BASE_INDENT + containerInset}
      height={rowHeight}
      leading={<DirectoryChevron isDir isExpanded />}
      icon={
        <FileExplorerIcon
          fileName={file.name}
          isDir={file.isDir ?? false}
          isExpanded={ancestor.isExpanded}
          isSymlink={file.isSymlink}
          className="shrink-0 text-muted-foreground"
          size={SIDEBAR_FILE_ROW_ICON_SIZE}
        />
      }
      label={ancestor.displayName ?? file.name}
    />
  )
}

export function FileExplorerStickyAncestors({
  ancestors,
  style,
  containerInset,
  indentSize,
  rowHeight,
}: {
  ancestors: VisibleFileTreeRow[]
  style: React.CSSProperties
  containerInset: number
  indentSize: number
  rowHeight: number
}) {
  return (
    <div className="file-tree-sticky-ancestors" style={style}>
      <div className="file-tree-sticky-ancestor-stack">
        {ancestors.map((ancestor) => (
          <StickyAncestorRow
            key={ancestor.file.path}
            ancestor={ancestor}
            containerInset={containerInset}
            indentSize={indentSize}
            rowHeight={rowHeight}
          />
        ))}
      </div>
    </div>
  )
}
