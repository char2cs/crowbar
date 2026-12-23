import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { Operation } from '@/core/entities/operation/operation'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { UNTITLED_CHAT_LABEL } from '@/core/entities/wire/chat/agent-chat'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey } from '@/core/stream/scope/host-scope'
import type { RowDecorations } from '@/features/window/space-rows/extension-row-actions'
import { folderMark, rowBadges, rowSubtitle } from '@/features/window/space-rows/row-decorations'

export interface RowFacts {
  folder?: Folder
  thread?: Thread
  owner: string | null
  ownerOff: boolean
  ready: boolean
  failed: boolean
  locked: boolean
  decorations: RowDecorations
}

export interface SpaceRowsInput {
  spaceId: string
  hostId: string
  tree: readonly TreeRow[]
  folders: EntityState['byKind']['folder']
  threads: EntityState['byKind']['thread']
  decorations: SpaceDecorations | undefined
  operations: Readonly<Record<string, Operation>>
}

export interface SpaceRows {
  rows: SidebarRow[]
  facts: ReadonlyMap<string, RowFacts>
}

type Removal = 'subtree' | 'lift'

const REMOVALS: Readonly<Record<string, Removal>> = {
  'thread.remove': 'subtree',
  'folder.remove': 'lift',
  'row.hold': 'lift',
}

const MAX_DEPTH = 64

const ownerOf = (folder: Folder | undefined) =>
  folder && folder.owner && folder.owner !== 'user' ? folder.owner : null

function removedRows({ spaceId, hostId, folders, threads, operations }: SpaceRowsInput) {
  const exists = ({ folderId, threadId }: Operation) =>
    folderId
      ? Boolean(folders[entityKey(hostId, folderId)])
      : Boolean(threadId && threads[entityKey(hostId, threadId)])
  const removed = new Map<string, Removal>()
  for (const op of Object.values(operations)) {
    const removal = REMOVALS[op.kind]
    const rowId = op.threadId ?? op.folderId
    if (removal && rowId && op.spaceId === spaceId && exists(op)) removed.set(rowId, removal)
  }
  return removed
}

function withoutRemoved(tree: readonly TreeRow[], removed: ReadonlyMap<string, Removal>) {
  if (removed.size === 0) return tree
  const byId = new Map(tree.map((row) => [row.id, row]))
  return tree.flatMap((row) => {
    if (removed.has(row.id)) return []
    let parentId = row.parentId
    for (let at = row.parentId; at; at = byId.get(at)?.parentId ?? null) {
      if (removed.get(at) === 'subtree') return []
      if (at === parentId && removed.has(at)) parentId = byId.get(at)?.parentId ?? null
    }
    return [{ ...row, parentId }]
  })
}

interface Records {
  folderOf: (rowId: string) => Folder | undefined
  isOff: (folderId: string | undefined) => boolean
}

function recordsOf({ spaceId, hostId, folders }: SpaceRowsInput): Records {
  const byId = (id: string) => folders[entityKey(hostId, id)]?.data
  const keyed = new Map(
    Object.entries(folders)
      .filter(([key, { data }]) => key === entityKey(hostId, data.id) && data.spaceId === spaceId)
      .flatMap(([, { data }]) =>
        data.forThread && !data.detached ? [[data.forThread, data] as const] : [],
      ),
  )
  const isOff = (folderId: string | undefined) => {
    let at = folderId ? byId(folderId) : undefined
    for (let depth = 0; at && depth < MAX_DEPTH; depth += 1) {
      if (ownerOf(at)) return !at.enabled
      at = at.parentId ? byId(at.parentId) : undefined
    }
    return false
  }
  return { folderOf: (rowId) => keyed.get(rowId) ?? byId(rowId), isOff }
}

function factsOf(row: TreeRow, input: SpaceRowsInput, { folderOf, isOff }: Records): RowFacts {
  const folder = folderOf(row.id)
  const thread = input.threads[entityKey(input.hostId, row.id)]?.data
  const onFolder = folder ? (input.decorations?.folder?.[folder.id] ?? []) : []
  const onThread = row.id !== folder?.id ? (input.decorations?.thread?.[row.id] ?? []) : []
  const decorations = [...onFolder, ...onThread]
  return {
    folder,
    thread,
    owner: ownerOf(folder),
    ownerOff: isOff(folder?.id ?? thread?.folderId),
    ready: Boolean(folder ?? thread) && folder?.state.kind !== 'busy',
    failed: folder?.state.kind === 'failed',
    locked: rowBadges(decorations).some((badge) => badge.lead),
    decorations,
  }
}

function drawn(row: TreeRow, spaceId: string, { folder, decorations }: RowFacts): SidebarRow {
  const isThread = row.kind === 'chat'
  const subtitle = rowSubtitle(decorations)
  const badges = rowBadges(decorations)
  const mark = folder && folderMark(folder)
  return {
    id: row.id,
    kind: row.kind,
    rank: row.rank,
    parentId: row.parentId,
    order: row.order,
    createdAt: row.createdAt,
    label: row.label || (isThread ? UNTITLED_CHAT_LABEL : ''),
    labelProvisional: isThread && !row.label,
    workspaceId: isThread ? row.id : spaceId,
    working: row.working,
    hasView: false,
    failure: row.failure,
    ...(subtitle.length > 0 && { subtitle }),
    ...(badges.length > 0 && { badges }),
    ...(mark && { mark }),
    ...(folder?.style.font === 'mono' && { mono: true }),
  }
}

export function spaceRows(input: SpaceRowsInput): SpaceRows {
  const records = recordsOf(input)
  const facts = new Map<string, RowFacts>()
  const rows = withoutRemoved(input.tree, removedRows(input)).map((row) => {
    const held = factsOf(row, input, records)
    facts.set(row.id, held)
    return drawn(row, input.spaceId, held)
  })
  return { rows, facts }
}
