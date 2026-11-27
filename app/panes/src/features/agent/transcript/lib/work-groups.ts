import type { ItemMap } from '@/features/agent/stores/lib/item-map'
import type {
  ReasoningItem,
  ToolItem,
  TranscriptItem,
} from '@/features/agent/stores/lib/transcript-items'
import type { DisplayRow } from '@/features/agent/transcript/lib/display-row'

const HIDDEN = new Set<ToolItem['family']>(['meta', 'plan'])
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
  isCall(item) && HIDDEN.has(item.family) && !asked(item)

function groupable(item: TranscriptItem | undefined): item is ToolItem | ReasoningItem {
  if (isThought(item)) return true
  if (!isCall(item) || asked(item)) return false
  return item.status === 'running' || item.status === 'ok'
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
  sameIds(a.members, b.members) &&
  sameIds(a.earlier, b.earlier)

function earlierWork(shown: string[], items: ItemMap): Map<string, string[]> {
  const found = new Map<string, string[]>()
  let run: string[] = []
  let turnId: string | undefined
  for (const id of shown) {
    const item = items.get(id)
    const work = isCall(item) || isThought(item)
    if (!work || item.turnId !== turnId) run = []
    turnId = item?.turnId
    if (!work) continue
    if (run.length > 0) found.set(id, run.slice())
    run.push(id)
  }
  return found
}

function afterEarlier(row: DisplayRow, found: Map<string, string[]>): DisplayRow {
  const head = row.members?.[0]
  const earlier = head ? found.get(head) : undefined
  return earlier ? { ...row, earlier } : row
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
  let group: OpenGroup | null = null
  const shown = order.filter((id) => !hidden(items.get(id)))
  for (const id of shown) group = place(rows, group, id, items.get(id))
  if (group && group.turnId === openTurn) group.row.open = true
  const found = earlierWork(shown, items)
  const keyed = rows.map((row) => afterEarlier(keyedByCall(row, items), found))
  return reuse(keyed, prev)
}

const stamp = (item: TranscriptItem) => Date.parse(item.at)

export function workedSeconds(members: TranscriptItem[], until?: string): number {
  const [first] = members
  if (!first) return 0
  const start = Date.parse(isThought(first) ? first.startedAt : first.at)
  const ends = members.flatMap((item) =>
    isCall(item) ? [stamp(item) + (item.body.durationMs ?? 0)] : [],
  )
  if (until) ends.push(Date.parse(until))
  const end = Math.max(...(ends.length ? ends : members.map(stamp)))
  return Math.max(0, Math.round((end - start) / MS_PER_SECOND))
}
