import type { ComponentProps, ReactElement } from 'react'
import { useFileClipboardStore } from '@/features/file-explorer/file-explorer-clipboard-store'
import type { FileEntry } from '@/features/file-system/file-entry'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import {
  SIDEBAR_FILE_ROW_ICON_SIZE,
  SidebarFileRow,
} from '@/components/sidebar/row/sidebar-file-row'
import { cn } from '@/lib/styling/class-names'
import type { FileTreeRowState } from '@/features/file-explorer/lib/row/file-tree-row-state'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { DirectoryChevron } from '../directory-chevron'

const FEEDBACK_LABEL = {
  'copied-path': '✓ path copied',
  'copied-rel': '✓ rel copied',
  created: '✓ created',
  err: '✕ failed',
} as const

interface FileExplorerEntryRowProps {
  file: FileEntry
  geometry: Required<
    Pick<ComponentProps<typeof SidebarFileRow>, 'depth' | 'indentSize' | 'height' | 'guides'>
  >
  displayName?: string
  rowState: FileTreeRowState
  dragOverPath: string | null
  isDragging: boolean
  searchQuery?: string
  rowId?: string
  fileFeedback?: Map<string, keyof typeof FEEDBACK_LABEL>
}

function renderHighlightedLabel(label: string, query: string | undefined) {
  const trimmedQuery = query?.trim()
  if (!trimmedQuery) return label

  const matchIndex = label.toLowerCase().indexOf(trimmedQuery.toLowerCase())
  if (matchIndex === -1) return label

  const matchEnd = matchIndex + trimmedQuery.length
  return (
    <>
      {label.slice(0, matchIndex)}
      <mark className="file-tree-search-highlight">{label.slice(matchIndex, matchEnd)}</mark>
      {label.slice(matchEnd)}
    </>
  )
}

function symlinked(file: FileEntry, icon: ReactElement) {
  if (!file.isSymlink || !file.symlinkTarget) return icon
  return (
    <WithTooltip
      content={`Symlink to: ${file.symlinkTarget}`}
      trigger={<span className="inline-flex">{icon}</span>}
    />
  )
}

function FileFeedback({ feedback }: { feedback: keyof typeof FEEDBACK_LABEL }) {
  return (
    <span className={cn('text-xs', feedback === 'err' ? 'text-destructive' : 'text-green-500')}>
      {FEEDBACK_LABEL[feedback]}
    </span>
  )
}

function EntryIcon({ file, isExpanded }: { file: FileEntry; isExpanded: boolean }) {
  return symlinked(
    file,
    <FileExplorerIcon
      fileName={file.name}
      isDir={file.isDir ?? false}
      isExpanded={isExpanded}
      isSymlink={file.isSymlink}
      className="shrink-0 text-muted-foreground"
      size={SIDEBAR_FILE_ROW_ICON_SIZE}
    />,
  )
}

export function FileExplorerEntryRow({
  file,
  geometry,
  displayName,
  rowState,
  dragOverPath,
  isDragging,
  searchQuery,
  rowId,
  fileFeedback,
}: FileExplorerEntryRowProps) {
  const isCut = useFileClipboardStore(
    (s) =>
      s.clipboard?.operation === 'cut' && s.clipboard.entries.some((e) => e.path === file.path),
  )
  const feedback = fileFeedback?.get(file.path)
  const { expanded: isExpanded, active: isActive, searchMatch: isSearchMatch } = rowState
  const isDir = file.isDir ?? false

  return (
    <SidebarFileRow
      {...geometry}
      id={rowId}
      role="treeitem"
      aria-level={geometry.depth + 1}
      aria-selected={isActive}
      aria-expanded={file.isDir ? isExpanded : undefined}
      data-file-path={file.path}
      data-is-dir={file.isDir}
      data-path={file.path}
      data-depth={geometry.depth}
      selected={isActive}
      dropTarget={dragOverPath === file.path}
      className={cn(
        isDragging && 'cursor-move',
        file.ignored && 'opacity-50',
        isCut && 'italic opacity-40',
        isSearchMatch && 'file-tree-search-match',
      )}
      leading={<DirectoryChevron isDir={isDir} isExpanded={isExpanded} />}
      icon={<EntryIcon file={file} isExpanded={isExpanded} />}
      label={renderHighlightedLabel(displayName ?? file.name, searchQuery)}
      trailing={feedback && <FileFeedback feedback={feedback} />}
    />
  )
}
