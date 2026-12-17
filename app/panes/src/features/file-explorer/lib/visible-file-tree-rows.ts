import type { FileEntry } from '@/features/file-system/types/file-entry'
import type { VisibleFileTreeRow } from './visible-file-tree-row'

interface BuildVisibleFileTreeRowsOptions {
  compactFolders?: boolean
}

interface CompactChain {
  file: FileEntry
  names: string[]
}

interface RowContext {
  expandedPaths: ReadonlySet<string>
  compactFolders: boolean
}

function isPlainFolder(item: FileEntry): boolean {
  return Boolean(item.isDir) && !item.isEditing && !item.isRenaming && !item.isNewItem
}

function getCompactFolderChild(item: FileEntry): FileEntry | null {
  if (!isPlainFolder(item) || item.children?.length !== 1) return null
  const child = item.children[0]
  return isPlainFolder(child) ? child : null
}

function followCompactChain(item: FileEntry, expandedPaths: ReadonlySet<string>): CompactChain {
  const child = expandedPaths.has(item.path) ? getCompactFolderChild(item) : null
  if (!child) return { file: item, names: [item.name] }
  const rest = followCompactChain(child, expandedPaths)
  return { file: rest.file, names: [item.name, ...rest.names] }
}

function rowsForItem(item: FileEntry, depth: number, context: RowContext): VisibleFileTreeRow[] {
  const chain = context.compactFolders
    ? followCompactChain(item, context.expandedPaths)
    : { file: item, names: [item.name] }
  const { file, names } = chain
  const isExpanded = Boolean(file.isDir && !file.isNewItem && context.expandedPaths.has(file.path))
  const row: VisibleFileTreeRow = {
    file,
    depth,
    isExpanded,
    displayName: names.length > 1 ? names.join('/') : undefined,
  }
  const children =
    isExpanded && file.children ? rowsForItems(file.children, depth + 1, context) : []
  return [row, ...children]
}

function rowsForItems(
  items: FileEntry[],
  depth: number,
  context: RowContext,
): VisibleFileTreeRow[] {
  return items.flatMap((item) => rowsForItem(item, depth, context))
}

export function buildVisibleFileTreeRows(
  files: FileEntry[],
  expandedPaths: ReadonlySet<string>,
  options: BuildVisibleFileTreeRowsOptions = {},
): VisibleFileTreeRow[] {
  return rowsForItems(files, 0, { expandedPaths, compactFolders: options.compactFolders === true })
}
