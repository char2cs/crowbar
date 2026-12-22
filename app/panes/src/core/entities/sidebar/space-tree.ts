import type { Operation } from '@/core/entities/operation/operation'
import type { OperationState } from '@/core/entities/operation/operation-state'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { createdInstant } from '@/lib/store/created-instant'

const RANK = { folder: 0, threadFolder: 1, thread: 2 } as const
const DRAWN: ReadonlySet<OperationState> = new Set(['accepted', 'running', 'failed'])

export interface TreeRow {
  id: string
  kind: 'folder' | 'chat'
  rank: (typeof RANK)[keyof typeof RANK]
  parentId: string | null
  order: number
  createdAt?: string
  label: string
  working: boolean
  failure?: string
}

export interface PendingThread {
  id: string
  parentId?: string
  label: string
  failure?: string
}

function isDrawn(op: Operation): boolean {
  if (op.kind !== 'thread.create' || op.dismissed) return false
  if (op.local === true) return op.state !== 'failed'
  return DRAWN.has(op.state)
}

export function pendingThreads(ops: readonly Operation[], spaceId: string): PendingThread[] {
  return ops.flatMap((op) => {
    if (op.spaceId !== spaceId || !op.threadId || !isDrawn(op)) return []
    const failure = op.state === 'failed' ? (op.error?.message ?? op.label) : undefined
    const parentId = op.parentThreadId || op.folderId
    return [{ id: op.threadId, parentId, label: op.label, failure }]
  })
}

interface Node {
  row: TreeRow
  parents: (string | undefined)[]
}

function folderNode(folder: Folder): Node {
  const failed = folder.state.kind === 'failed'
  return {
    parents: [folder.parentId],
    row: {
      id: folder.id,
      kind: 'folder',
      rank: folder.forThread ? RANK.threadFolder : RANK.folder,
      parentId: null,
      order: folder.order,
      label: folder.style.label ?? '',
      working: folder.state.kind === 'busy',
      failure: failed ? folder.state.reason : undefined,
    },
  }
}

function threadNode(thread: Thread): Node {
  return {
    parents: [thread.parentThreadId, thread.folderId],
    row: {
      id: thread.thread,
      kind: 'chat',
      rank: RANK.thread,
      parentId: null,
      order: thread.order,
      createdAt: thread.createdAt,
      label: thread.title,
      working: thread.state === 'running',
      failure: thread.moveFailed,
    },
  }
}

function pendingNode({ id, parentId, label, failure }: PendingThread): Node {
  return {
    parents: [parentId],
    row: {
      id,
      kind: 'chat',
      rank: RANK.thread,
      parentId: null,
      order: Number.MAX_SAFE_INTEGER,
      label,
      working: !failure,
      failure,
    },
  }
}

function merged(folder: Folder, thread: Node): Node {
  const own = folderNode(folder)
  const labelled = folder.style.titleFrom === 'label'
  return {
    parents: own.parents,
    row: {
      ...own.row,
      id: thread.row.id,
      kind: labelled ? 'folder' : 'chat',
      createdAt: thread.row.createdAt,
      label: labelled ? own.row.label : thread.row.label,
      working: own.row.working || thread.row.working,
      failure: own.row.failure ?? thread.row.failure,
    },
  }
}

function nodesOf(folders: readonly Folder[], loose: Map<string, Node>) {
  const nodes = new Map<string, Node>()
  const alias = new Map<string, string>()
  for (const folder of folders) {
    if (folder.detached) continue
    const thread = folder.forThread ? loose.get(folder.forThread) : undefined
    if (!thread) {
      nodes.set(folder.id, folderNode(folder))
      continue
    }
    alias.set(folder.id, thread.row.id)
    nodes.set(thread.row.id, merged(folder, thread))
  }
  for (const [id, node] of loose) if (!nodes.has(id)) nodes.set(id, node)
  return { nodes, alias }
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

export function spaceTree(
  folders: readonly Folder[],
  threads: readonly Thread[],
  pending: readonly PendingThread[],
): TreeRow[] {
  const loose = new Map(pending.map((p) => [p.id, pendingNode(p)]))
  for (const thread of threads) loose.set(thread.thread, threadNode(thread))
  const { nodes, alias } = nodesOf(folders, loose)
  const parents = new Map<string, string | null>()
  for (const [id, node] of nodes) {
    const found = node.parents
      .map((parent) => (parent ? (alias.get(parent) ?? parent) : undefined))
      .find((parent) => parent !== undefined && parent !== id && nodes.has(parent))
    parents.set(id, found ?? null)
  }
  return [...nodes.values()]
    .map(({ row }) => ({
      ...row,
      parentId: closesCycle(row.id, parents) ? null : (parents.get(row.id) ?? null),
    }))
    .sort(compareRows)
}
