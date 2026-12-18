import type { ChangeRow } from '@/changes/tree/model/change-row'
import type { ChangedFile } from '@/changes/tree/model/changed-file'
import type { ChangedFileRow } from '@/changes/tree/model/changed-file-row'
import type { ChangedFolderRow } from '@/changes/tree/model/changed-folder-row'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import type { FolderNode } from '@/changes/tree/model/folder-node'
import type { ViewedMarks } from '@/changes/viewed/viewed-marks'
import { buildFolderTree } from './folder-tree'

interface Context {
  threads: ChangesStatus['threads']
  viewed: ViewedMarks
  folded: ReadonlySet<string>
}

function byText(left: string, right: string): number {
  if (left === right) return 0
  return left < right ? -1 : 1
}

function isViewed(viewed: ViewedMarks, file: ChangedFile): boolean {
  return viewed[file.path] === file.signature
}

function filesUnder(node: FolderNode): ChangedFile[] {
  const below = [...node.folders.values()].flatMap(filesUnder)
  return [...node.files.map((entry) => entry.file), ...below]
}

function chainOf(start: FolderNode): { label: string; node: FolderNode } {
  const names = [start.name]
  let node = start
  while (node.files.length === 0 && node.folders.size === 1) {
    node = [...node.folders.values()][0]
    names.push(node.name)
  }
  return { label: names.join('/'), node }
}

function fileRow(entry: FolderNode['files'][number], depth: number, ctx: Context): ChangedFileRow {
  return {
    kind: 'file',
    file: entry.file,
    name: entry.label,
    depth,
    threads: ctx.threads[entry.file.path] ?? 0,
    viewed: isViewed(ctx.viewed, entry.file),
  }
}

function folderRow(
  end: { label: string; node: FolderNode },
  depth: number,
  ctx: Context,
): ChangedFolderRow {
  const files = filesUnder(end.node)
  return {
    kind: 'folder',
    path: end.node.path,
    label: end.label,
    depth,
    expanded: !ctx.folded.has(end.node.path),
    marks: files.map((file) => ({ path: file.path, signature: file.signature })),
    viewed: files.filter((file) => isViewed(ctx.viewed, file)).length,
  }
}

function folderRows(start: FolderNode, depth: number, ctx: Context): ChangeRow[] {
  const end = chainOf(start)
  const row = folderRow(end, depth, ctx)
  return row.expanded ? [row, ...levelRows(end.node, depth + 1, ctx)] : [row]
}

function levelRows(node: FolderNode, depth: number, ctx: Context): ChangeRow[] {
  const folders = [...node.folders.values()]
    .sort((left, right) => byText(left.name.toLowerCase(), right.name.toLowerCase()))
    .flatMap((child) => folderRows(child, depth, ctx))
  const files = [...node.files]
    .sort((left, right) => byText(left.file.path.toLowerCase(), right.file.path.toLowerCase()))
    .map((entry) => fileRow(entry, depth, ctx))
  return [...folders, ...files]
}

export function changedRows(
  status: Pick<ChangesStatus, 'files' | 'threads'>,
  viewed: ViewedMarks,
  folded: ReadonlySet<string>,
): ChangeRow[] {
  const ctx = { threads: status.threads, viewed, folded }
  return levelRows(buildFolderTree(status.files), 0, ctx)
}
