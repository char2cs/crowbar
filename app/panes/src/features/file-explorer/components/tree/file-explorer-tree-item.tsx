import type React from 'react'
import { memo } from 'react'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { SIDEBAR_FILE_ROW_BASE_INDENT } from '@/components/sidebar/row/sidebar-file-row'
import type { TreeGuideTarget } from '@/components/sidebar/tree-guide/tree-guide-target'
import { TreeGuides } from '@/components/sidebar/tree-guide/tree-guides'
import type { FileTreeRowState } from '../../lib/row/file-tree-row-state'
import { FileExplorerEditRow } from './file-explorer-edit-row'
import { FileExplorerEntryRow } from './file-explorer-entry-row'

function areGuideTargetsEqual(
  previous: Array<TreeGuideTarget | null>,
  next: Array<TreeGuideTarget | null>,
): boolean {
  if (previous.length !== next.length) return false

  return previous.every((previousTarget, index) => {
    const nextTarget = next[index]
    if (previousTarget === nextTarget) return true
    if (!previousTarget || !nextTarget) return false

    return (
      previousTarget.path === nextTarget.path &&
      previousTarget.name === nextTarget.name &&
      previousTarget.isDir === nextTarget.isDir &&
      previousTarget.isActive === nextTarget.isActive
    )
  })
}

interface FileExplorerTreeItemProps {
  file: FileEntry
  depth: number
  displayName?: string
  guideTargets: Array<TreeGuideTarget | null>
  previousDepth: number
  nextDepth: number
  indentSize: number
  rowHeight: number
  rowState: FileTreeRowState
  dragOverPath: string | null
  isDragging: boolean
  editingValue: string
  onEditingValueChange: (value: string) => void
  onKeyDown: (e: React.KeyboardEvent, file: FileEntry) => void
  onBlur: (file: FileEntry) => void
  searchQuery?: string
  rowId?: string
  fileFeedback?: Map<string, 'copied-path' | 'copied-rel' | 'created' | 'err'>
}

function rowGeometry(props: FileExplorerTreeItemProps) {
  const guides = (
    <TreeGuides
      depth={props.depth}
      baseIndent={SIDEBAR_FILE_ROW_BASE_INDENT}
      indentSize={props.indentSize}
      previousDepth={props.previousDepth}
      nextDepth={props.nextDepth}
      targets={props.guideTargets}
    />
  )
  return { depth: props.depth, indentSize: props.indentSize, height: props.rowHeight, guides }
}

function FileExplorerTreeItemComponent(props: FileExplorerTreeItemProps) {
  const { file } = props
  const geometry = rowGeometry(props)

  if (file.isEditing || file.isRenaming) {
    return (
      <FileExplorerEditRow
        file={file}
        geometry={geometry}
        editingValue={props.editingValue}
        onEditingValueChange={props.onEditingValueChange}
        onKeyDown={props.onKeyDown}
        onBlur={props.onBlur}
      />
    )
  }

  return (
    <FileExplorerEntryRow
      file={file}
      geometry={geometry}
      displayName={props.displayName}
      rowState={props.rowState}
      dragOverPath={props.dragOverPath}
      isDragging={props.isDragging}
      searchQuery={props.searchQuery}
      rowId={props.rowId}
      fileFeedback={props.fileFeedback}
    />
  )
}

export const FileExplorerTreeItem = memo(
  FileExplorerTreeItemComponent,
  (prev, next) =>
    prev.file === next.file &&
    prev.depth === next.depth &&
    prev.displayName === next.displayName &&
    areGuideTargetsEqual(prev.guideTargets, next.guideTargets) &&
    prev.previousDepth === next.previousDepth &&
    prev.nextDepth === next.nextDepth &&
    prev.indentSize === next.indentSize &&
    prev.rowHeight === next.rowHeight &&
    prev.rowState.expanded === next.rowState.expanded &&
    prev.rowState.active === next.rowState.active &&
    prev.rowState.searchMatch === next.rowState.searchMatch &&
    prev.dragOverPath === next.dragOverPath &&
    prev.isDragging === next.isDragging &&
    prev.editingValue === next.editingValue &&
    prev.onEditingValueChange === next.onEditingValueChange &&
    prev.onKeyDown === next.onKeyDown &&
    prev.onBlur === next.onBlur &&
    prev.searchQuery === next.searchQuery &&
    prev.rowId === next.rowId &&
    prev.fileFeedback?.get(prev.file.path) === next.fileFeedback?.get(next.file.path),
)
