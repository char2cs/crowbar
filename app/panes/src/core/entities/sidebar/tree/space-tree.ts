import type { PendingThread } from '@/core/entities/sidebar/tree/pending-thread'
import { RANK, type TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { createdInstant } from '@/lib/store/created-instant'

interface Node {
  row: TreeRow
  parents: (string | undefined)[]
}

function folderNode(folder: Folder): Node {
  const failed = folder.state.kind === 'failed'
  const row: TreeRow = {
    id: folder.id,
    kind: 'folder',
    rank: folder.forThread ? RANK.threadFolder : RANK.folder,
    parentId: null,
    order: folder.order,
    label: folder.style.label ?? '',
    working: folder.state.kind === 'busy',
    failure: failed ? folder.state.reason : undefined,
  }
  return { parents: [folder.parentId], row }
}

type ChatFields = Pick<TreeRow, 'id' | 'order' | 'createdAt' | 'label' | 'working' | 'failure'>

function chatNode(parents: Node['parents'], fields: ChatFields): Node {
  const row: TreeRow = { ...fields, kind: 'chat', rank: RANK.thread, parentId: null }
  return { parents, row }
}

function threadNode(thread: Thread): Node {
  const { thread: id, order, createdAt, title: label, moveFailed: failure } = thread
  const working = thread.state === 'running'
  const parents = [thread.parentThreadId, thread.folderId]
  return chatNode(parents, { id, order, createdAt, label, working, failure })
}

function pendingNode({ id, parentId, label, failure }: PendingThread): Node {
  const order = Number.MAX_SAFE_INTEGER
  return chatNode([parentId], { id, order, label, working: !failure, failure })
}

function merged(folder: Folder, thread: Node): Node {
  const own = folderNode(folder)
  const labelled = folder.style.titleFrom === 'label'
  const row: TreeRow = {
    ...own.row,
    id: thread.row.id,
    kind: labelled ? own.row.kind : thread.row.kind,
    createdAt: thread.row.createdAt,
    label: labelled ? own.row.label : thread.row.label,
    working: own.row.working || thread.row.working,
    failure: own.row.failure ?? thread.row.failure,
  }
  return { parents: own.parents, row }
}

interface Filed {
  loose: ReadonlyMap<string, Node>
  nodes: Map<string, Node>
  alias: Map<string, string>
}

function fileFolder(folder: Folder, { loose, nodes, alias }: Filed): void {
  const thread = folder.forThread ? loose.get(folder.forThread) : undefined
  if (!thread) return void nodes.set(folder.id, folderNode(folder))
  alias.set(folder.id, thread.row.id)
  nodes.set(thread.row.id, merged(folder, thread))
}

function nodesOf(folders: readonly Folder[], loose: ReadonlyMap<string, Node>) {
  const filed: Filed = { loose, nodes: new Map(), alias: new Map() }
  for (const folder of folders.filter((f) => !f.detached)) fileFolder(folder, filed)
  for (const [id, node] of loose) if (!filed.nodes.has(id)) filed.nodes.set(id, node)
  return filed
}

function closesCycle(id: string, parents: ReadonlyMap<string, string | null>): boolean {
  const seen = new Set<string>()
  for (let at = parents.get(id); at; at = parents.get(at)) {
    if (at === id) return true
    if (seen.has(at)) return false
    seen.add(at)
  }
  return false
}

function compareRows(a: TreeRow, b: TreeRow): number {
  const placed = a.order - b.order || a.rank - b.rank
  if (placed !== 0) return placed
  const age = createdInstant(a.createdAt) - createdInstant(b.createdAt)
  return age || a.id.localeCompare(b.id)
}

type Gone = ReadonlyMap<string, Folder>

interface Placed {
  row: TreeRow
  path: TreeRow[]
}

function standsAt(parent: string, gone: Gone): { at: string | undefined; path: TreeRow[] } {
  const path: TreeRow[] = []
  let at: string | undefined = parent
  for (let folder = gone.get(parent); folder && path.length < gone.size;) {
    path.unshift(folderNode(folder).row)
    at = folder.parentId
    folder = at ? gone.get(at) : undefined
  }
  return { at, path }
}

function placedUnder(
  row: TreeRow,
  parent: string,
  { nodes, alias }: Filed,
  gone: Gone,
): Placed | undefined {
  const { at, path } = standsAt(alias.get(parent) ?? parent, gone)
  const found = at ? (alias.get(at) ?? at) : undefined
  const known = found !== undefined && found !== row.id && nodes.has(found)
  if (!known && path.length === 0) return undefined
  return { row: { ...row, parentId: known ? found : null }, path: [...path, row] }
}

function placeOf({ row, parents }: Node, filed: Filed, gone: Gone): Placed {
  for (const parent of parents) {
    const placed = parent ? placedUnder(row, parent, filed, gone) : undefined
    if (placed) return placed
  }
  return { row, path: [row] }
}

function comparePlaced(a: Placed, b: Placed): number {
  const apart = a.path.findIndex((row, i) => i < b.path.length && compareRows(row, b.path[i]) !== 0)
  return apart < 0 ? a.path.length - b.path.length : compareRows(a.path[apart], b.path[apart])
}

function renumbered(placed: readonly Placed[]): TreeRow[] {
  const spliced = new Set(placed.filter((p) => p.path.length > 1).map((p) => p.row.parentId))
  const seen = new Map<string | null, number>()
  return placed.map(({ row }) => {
    if (!spliced.has(row.parentId)) return row
    const order = seen.get(row.parentId) ?? 0
    seen.set(row.parentId, order + 1)
    return { ...row, order }
  })
}

export function spaceTree(
  folders: readonly Folder[],
  threads: readonly Thread[],
  pending: readonly PendingThread[],
): TreeRow[] {
  const loose = new Map(pending.map((p) => [p.id, pendingNode(p)]))
  for (const thread of threads) loose.set(thread.thread, threadNode(thread))
  const filed = nodesOf(folders, loose)
  const gone = new Map(folders.filter((f) => f.detached).map((f) => [f.id, f]))
  const placed = [...filed.nodes.values()].map((node) => placeOf(node, filed, gone))
  const parents = new Map(placed.map(({ row }) => [row.id, row.parentId]))
  for (const { row } of placed) if (closesCycle(row.id, parents)) row.parentId = null
  return renumbered(placed.sort(comparePlaced))
}
