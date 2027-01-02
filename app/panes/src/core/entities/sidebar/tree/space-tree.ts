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
  return { parents: [folder.parentThreadId, folder.parentId], row }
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

function circlesOf(placed: readonly Placed[]): ReadonlySet<string> {
  const parents = new Map(placed.map(({ row }) => [row.id, row.parentId]))
  return new Set([...parents.keys()].filter((id) => closesCycle(id, parents)))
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

interface Stand {
  at: string | undefined
  path: TreeRow[]
}

function standsAt(at: string | undefined, gone: Gone, path: TreeRow[] = []): Stand {
  const folder = at ? gone.get(at) : undefined
  const climbs = folder !== undefined && path.length < gone.size
  if (!climbs) return { at, path }
  return standsAt(folder.parentId, gone, [folderNode(folder).row, ...path])
}

function placedUnder(row: TreeRow, parent: string, { nodes, alias }: Filed, gone: Gone) {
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
  const differs = a.path
    .slice(0, b.path.length)
    .map((row, depth) => compareRows(row, b.path[depth]))
    .find((compared) => compared !== 0)
  return differs ?? a.path.length - b.path.length
}

function renumbered(placed: readonly Placed[]): TreeRow[] {
  const spliced = new Set(placed.flatMap((p) => (p.path.length > 1 ? [p.row.parentId] : [])))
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
  const gone = new Map(folders.flatMap((f) => (f.detached ? [[f.id, f] as const] : [])))
  const nodes = [...filed.nodes.values()]
  const hung = nodes.map((node) => placeOf(node, filed, gone))
  const circling = circlesOf(hung)
  const placed = nodes.map((node, at) =>
    circling.has(node.row.id)
      ? placeOf({ row: node.row, parents: node.parents.slice(1) }, filed, gone)
      : hung[at],
  )
  const circles = circlesOf(placed)
  for (const { row } of placed) if (circles.has(row.id)) row.parentId = null
  return renumbered(placed.sort(comparePlaced))
}
