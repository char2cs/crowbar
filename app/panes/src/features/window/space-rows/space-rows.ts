import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { Operation } from '@/core/entities/operation/operation'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { UNTITLED_CHAT_LABEL } from '@/core/entities/wire/chat/agent-chat'
import { entityKey } from '@/core/stream/scope/host-scope'
import { folderMark, rowBadges, rowSubtitle } from '@/features/window/space-rows/row-decorations'
import { rowFactsOf, type RowFacts } from '@/features/window/space-rows/row-facts'

export interface SpaceRows {
  rows: SidebarRow[]
  facts: ReadonlyMap<string, RowFacts>
}

type Input = Parameters<typeof rowFactsOf>[0] & {
  tree: readonly TreeRow[]
  operations: Readonly<Record<string, Operation>>
}

const SUBTREE = 'subtree'
const LIFT = 'lift'

type Removal = typeof SUBTREE | typeof LIFT

const REMOVALS: Readonly<Record<string, Removal>> = {
  'thread.remove': SUBTREE,
  'folder.remove': LIFT,
  'row.hold': SUBTREE,
}

function stillStored({ hostId, folders, threads }: Input, { folderId, threadId }: Operation) {
  if (folderId) return Boolean(folders[entityKey(hostId, folderId)])
  return Boolean(threadId && threads[entityKey(hostId, threadId)])
}

function removedRows(input: Input): ReadonlyMap<string, Removal> {
  const held = Object.values(input.operations).filter(
    (op) => op.spaceId === input.spaceId && stillStored(input, op),
  )
  return new Map(
    held.flatMap((op) => {
      const removal = REMOVALS[op.kind]
      const rowId = op.threadId ?? op.folderId
      return removal && rowId ? [[rowId, removal] as const] : []
    }),
  )
}

function ancestorsOf(byId: ReadonlyMap<string, TreeRow>, id: string | null): string[] {
  if (!id) return []
  return [id, ...ancestorsOf(byId, byId.get(id)?.parentId ?? null)]
}

function withoutRemoved(tree: readonly TreeRow[], removed: ReadonlyMap<string, Removal>) {
  if (removed.size === 0) return tree
  const byId = new Map(tree.map((row) => [row.id, row]))
  return tree.flatMap((row) => {
    const ancestors = ancestorsOf(byId, row.parentId)
    const gone = removed.has(row.id) || ancestors.some((id) => removed.get(id) === SUBTREE)
    if (gone) return []
    return [{ ...row, parentId: ancestors.find((id) => !removed.has(id)) ?? null }]
  })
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

export function spaceRows(input: Input): SpaceRows {
  const factsOf = rowFactsOf(input)
  const facts = new Map<string, RowFacts>()
  const rows = withoutRemoved(input.tree, removedRows(input)).map((row) => {
    const held = factsOf(row)
    facts.set(row.id, held)
    return drawn(row, input.spaceId, held)
  })
  return { rows, facts }
}
