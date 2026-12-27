import type { ChangedFolder } from '@/changes/tree/folder/changed-folder'
import type { ChangeRow } from '@/changes/tree/node/change-row'

function folderRows(
  folder: ChangedFolder,
  depth: number,
  folded: ReadonlySet<string>,
): ChangeRow[] {
  const { path } = folder
  const expanded = !folded.has(path)
  const row: ChangeRow = { kind: 'folder', path, depth, folder, expanded }
  return expanded ? [row, ...changedRows(folder, folded, depth + 1)] : [row]
}

export function changedRows(
  folder: ChangedFolder,
  folded: ReadonlySet<string>,
  depth = 0,
): ChangeRow[] {
  const files = folder.files.map((entry): ChangeRow => ({
    kind: 'file',
    path: entry.file.path,
    depth,
    entry,
  }))
  return [...folder.folders.flatMap((below) => folderRows(below, depth, folded)), ...files]
}
