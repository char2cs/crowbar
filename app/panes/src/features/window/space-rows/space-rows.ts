import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { UNTITLED_CHAT_LABEL } from '@/core/entities/wire/chat/agent-chat'
import { rowsLeft } from '@/features/window/space-rows/removal/rows-left'
import type { RemovalRecords } from '@/features/window/space-rows/removal/removal-records'
import { folderMark, rowBadges, rowSubtitle } from '@/features/window/space-rows/row-decorations'
import { rowFactsOf, type RowFacts } from '@/features/window/space-rows/row-facts'

export interface SpaceRows {
  rows: SidebarRow[]
  facts: ReadonlyMap<string, RowFacts>
}

type Input = Parameters<typeof rowFactsOf>[0] & RemovalRecords & { tree: readonly TreeRow[] }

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
  const facts = new Map(input.tree.map((row) => [row.id, factsOf(row)]))
  const rows = rowsLeft(input.tree, facts, input).map((row) =>
    drawn(row, input.spaceId, facts.get(row.id) ?? factsOf(row)),
  )
  return { rows, facts }
}
