import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import type { ReasoningItem } from '@/features/agent/stores/item/dialogue/reasoning-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { DisplayRow } from '@/features/agent/transcript/lib/layout/display-row'

const HIDDEN: readonly ToolItem['family'][] = ['meta', 'plan']
const MS_PER_SECOND = 1000

interface OpenGroup {
  row: DisplayRow & { members: string[] }
  turnId?: string
}

const isCall = (item: TranscriptItem | undefined): item is ToolItem => item?.kind === 'tool'

const isThought = (item: TranscriptItem | undefined): item is ReasoningItem =>
  item?.kind === 'reasoning'

const asked = (item: ToolItem) => item.askId !== undefined || item.askNote !== undefined

const hidden = (item: TranscriptItem | undefined) =>
  isCall(item) && HIDDEN.includes(item.family) && !asked(item)

function groupable(item: TranscriptItem | undefined): item is ToolItem | ReasoningItem {
  if (isThought(item)) return true
  if (!isCall(item) || asked(item)) return false
  return item.status === 'running' || item.status === 'ok'
}

export function regroups(was: TranscriptItem | undefined, next: TranscriptItem): boolean {
  if (!was || was.kind !== next.kind) return true
  if (was.turnId !== next.turnId) return true
  if (was.at !== next.at) return true
  if (hidden(was) !== hidden(next)) return true
  return groupable(was) !== groupable(next)
}

function place(
  rows: DisplayRow[],
  group: OpenGroup | null,
  id: string,
  item: TranscriptItem | undefined,
): OpenGroup | null {
  const current = group?.turnId === item?.turnId ? group : null
  if (current && groupable(item)) {
    current.row.members.push(id)
    return current
  }
  if (current && item?.at) current.row.until = item.at
  if (!groupable(item)) {
    rows.push({ id })
    return null
  }
  const row = { id, members: [id] }
  rows.push(row)
  return { row, turnId: item.turnId }
}

function keyedByCall(row: DisplayRow, items: ItemMap): DisplayRow {
  if (!row.members) return row
  const lead = row.members.find((id) => isCall(items.get(id))) ?? row.members[0]
  return { ...row, id: `g:${lead}` }
}

const sameIds = (a: string[] = [], b: string[] = []) =>
  a.length === b.length && a.every((id, i) => id === b[i])

const sameRow = (a: DisplayRow, b: DisplayRow) =>
  a.until === b.until &&
  a.open === b.open &&
  a.before?.steps === b.before?.steps &&
  sameIds(a.members, b.members) &&
  sameIds(a.earlier, b.earlier)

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

function groupRows(shown: string[], items: ItemMap): [DisplayRow[], OpenGroup | null] {
  const rows: DisplayRow[] = []
  let group: OpenGroup | null = null
  let run: string[] = []
  let turnId: string | undefined
  for (const id of shown) {
    const item = items.get(id)
    const work = isCall(item) || isThought(item)
    if (!work || item.turnId !== turnId) run = []
    turnId = item?.turnId
    const next = place(rows, group, id, item)
    const opensAfterWork = next !== group && run.length > 0
    if (next && opensAfterWork) next.row.earlier = run.slice()
    if (work) run.push(id)
    group = next
  }
  return [rows, group]
}

interface WorkEdges {
  openTurn: string | null
  before?: EarlierWork
}

export function workRows(
  order: string[],
  items: ItemMap,
  { openTurn, before }: WorkEdges,
  prev?: DisplayRow[],
): DisplayRow[] {
  const shown = order.filter((id) => !hidden(items.get(id)))
  const [rows, group] = groupRows(shown, items)
  if (group && group.turnId === openTurn) group.row.open = true
  const first = before && rows.find((row) => row.members)
  if (first) first.before = before
  const keyed = rows.map((row) => keyedByCall(row, items))
  return reuse(keyed, prev)
}

export function workAhead(
  order: string[],
  items: ItemMap,
  cut: number,
  before?: EarlierWork,
): EarlierWork | undefined {
  const kept = new Set(order.slice(cut))
  const first = workRows(order, items, { openTurn: null, before }).find((row) =>
    (row.members ?? [row.id]).some((id) => kept.has(id)),
  )
  const ahead = first?.members?.filter((id) => !kept.has(id)) ?? []
  const lead = items.get(ahead[0] ?? '')
  if (!lead) return first?.before
  const { steps, since } = first?.before ?? { steps: 0, since: startOf(lead) }
  return { steps: steps + ahead.length, since }
}

const startOf = (item: TranscriptItem) => (isThought(item) ? item.startedAt : item.at)

const stamp = (item: TranscriptItem) => Date.parse(item.at)

export function workedSeconds(members: TranscriptItem[], until?: string, since?: string): number {
  const [first] = members
  if (!first) return 0
  const start = Date.parse(since ?? startOf(first))
  const ends = members.flatMap((item) =>
    isCall(item) ? [stamp(item) + (item.body.durationMs ?? 0)] : [],
  )
  if (until) ends.push(Date.parse(until))
  const end = Math.max(...(ends.length ? ends : members.map(stamp)))
  return Math.max(0, Math.round((end - start) / MS_PER_SECOND))
}
