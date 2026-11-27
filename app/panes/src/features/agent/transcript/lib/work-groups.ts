import type { ItemMap } from '@/features/agent/stores/lib/item-map'
import type {
  ReasoningItem,
  ToolItem,
  TranscriptItem,
} from '@/features/agent/stores/lib/transcript-items'

export interface DisplayRow {
  id: string
  members?: string[]
  until?: string
  open?: true
}

const HIDDEN = new Set<ToolItem['family']>(['meta', 'plan'])

const asked = (item: ToolItem) => item.askId !== undefined || item.askNote !== undefined

const hidden = (item: TranscriptItem | undefined) =>
  item?.kind === 'tool' && HIDDEN.has(item.family) && !asked(item)

const groupable = (item: TranscriptItem | undefined): item is ToolItem | ReasoningItem =>
  item?.kind === 'reasoning' ||
  (item?.kind === 'tool' && !asked(item) && (item.status === 'running' || item.status === 'ok'))

function sameRow(a: DisplayRow, b: DisplayRow): boolean {
  if (a.until !== b.until || a.open !== b.open) return false
  const [x, y] = [a.members ?? [], b.members ?? []]
  return x.length === y.length && x.every((id, i) => id === y[i])
}

function reuse(rows: DisplayRow[], prev: DisplayRow[] | undefined): DisplayRow[] {
  if (!prev) return rows
  const known = new Map(prev.map((row) => [row.id, row]))
  const next = rows.map((row) => {
    const old = known.get(row.id)
    return old && sameRow(old, row) ? old : row
  })
  const unchanged = next.length === prev.length && next.every((row, i) => row === prev[i])
  return unchanged ? prev : next
}

export function workRows(
  order: string[],
  items: ItemMap,
  openTurn: string | null,
  prev?: DisplayRow[],
): DisplayRow[] {
  const rows: DisplayRow[] = []
  let group: { row: DisplayRow & { members: string[] }; turnId?: string } | null = null
  for (const id of order) {
    const item = items.get(id)
    if (hidden(item)) continue
    const sameTurn = group !== null && group.turnId === item?.turnId
    if (group && sameTurn && groupable(item)) {
      group.row.members.push(id)
      continue
    }
    if (group && sameTurn && item?.at) group.row.until = item.at
    group = groupable(item) ? { row: { id: `g:${id}`, members: [id] }, turnId: item.turnId } : null
    rows.push(group?.row ?? { id })
  }
  if (group && group.turnId === openTurn) group.row.open = true
  return reuse(rows, prev)
}

export function workedSeconds(members: TranscriptItem[], until?: string): number {
  const [first] = members
  if (!first) return 0
  const start = Date.parse(first.kind === 'reasoning' ? first.startedAt : first.at)
  const ends = members.map(
    (item) => Date.parse(item.at) + (item.kind === 'tool' ? (item.body.durationMs ?? 0) : 0),
  )
  if (until) ends.push(Date.parse(until))
  return Math.max(0, Math.round((Math.max(...ends) - start) / 1000))
}
