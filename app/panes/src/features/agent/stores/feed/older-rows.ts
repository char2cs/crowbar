import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { emptyFeed, FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { retold } from '@/features/agent/stores/fold/text-fold'
import { planItemId } from '@/features/agent/stores/item/transcript-items'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'

const RECORDS = [
  ...['prompts', 'subagentScopes', 'plan', 'output', 'traceless'],
  ...['efforts', 'providers', 'models', 'calls'],
] as const satisfies readonly (keyof TurnFacts)[]
const MAIN_PLAN = ''
const TEXT = 'text'
const RUNNING = 'running'

const union = (older: string[], held: string[]) => [...new Set([...older, ...held])]

function mergeFacts(held: TurnFacts, older: TurnFacts): TurnFacts {
  const { [MAIN_PLAN]: _past, ...plan } = older.plan
  const facts = { ...held }
  const earlier = { ...older, plan }
  for (const key of RECORDS) Object.assign(facts, { [key]: { ...earlier[key], ...held[key] } })
  facts.shells = union(older.shells, held.shells)
  return facts
}

function mergeLists(older: Record<string, string[]>, held: Record<string, string[]>) {
  const merged = { ...older, ...held }
  for (const key of Object.keys(older)) merged[key] = union(older[key] ?? [], held[key] ?? [])
  return merged
}

function joined(held: TranscriptItem | undefined, older: TranscriptItem): TranscriptItem {
  if (!held) return older
  const split = held.kind === TEXT && older.kind === TEXT && older.seq < held.seq
  if (!split) return held
  const chunks = { ...older.chunks, ...held.chunks }
  const reply = older.reply ?? held.reply
  const fullSeq = held.fullSeq ?? older.fullSeq
  return retold({ ...held, seq: older.seq, at: older.at, chunks, reply, fullSeq })
}

function overtaken(item: TranscriptItem): TranscriptItem {
  const endedAt = item.at
  if (item.kind === TEXT) return { ...item, settled: true }
  if (item.kind === 'tool' && item.status === RUNNING) return { ...item, status: 'abandoned' }
  if (item.kind === 'shell' && item.status === RUNNING)
    return { ...item, status: 'stopped', endedAt }
  const working = item.kind === 'subagent' && ['starting', RUNNING].includes(item.status)
  return working ? { ...item, status: 'interrupted', endedAt } : item
}

function mergeItems(feed: ChatFeed, older: ChatFeed) {
  const items = feed.items.edit()
  const running = feed.facts.running?.turnId
  for (const item of older.items.all()) {
    const held = feed.items.get(item.id)
    const next = joined(held, item)
    const over = !held && (running === undefined || item.turnId !== running)
    items.set(over ? overtaken(next) : next)
  }
  return items.finish()
}

function mergeOpen(feed: ChatFeed, older: ChatFeed): Record<string, string[]> {
  const turn = feed.facts.running?.turnId
  const open = (turn ? older.unsettled[turn] : undefined)?.filter((id) => !feed.items.has(id)) ?? []
  if (!turn || open.length === 0) return feed.unsettled
  return { ...feed.unsettled, [turn]: union(open, feed.unsettled[turn] ?? []) }
}

const hasPlan = (feed: ChatFeed, turn: string) => feed.items.has(planItemId(turn))

function placePlan(merged: ChatFeed, older: ChatFeed): string[] {
  const { order, items } = merged
  const last = older.items.get(older.order.at(-1) ?? '')?.turnId
  if (!last) return order
  const planned = hasPlan(older, last) && last !== merged.facts.running?.turnId
  if (!planned) return order
  const id = planItemId(last)
  if (order.includes(id)) return order
  const end = order.map((other) => items.get(other)?.turnId).lastIndexOf(last) + 1
  return [...order.slice(0, end), id, ...order.slice(end)]
}

function mergeOrder(feed: ChatFeed, older: ChatFeed): string[] {
  const placed = new Set(older.order)
  const carried = (id: string) => {
    const seq = feed.items.get(id)?.seq ?? 0
    return seq > 0 && seq <= feed.from
  }
  const rest = feed.order.filter((id) => !placed.has(id))
  return [...rest.filter(carried), ...older.order, ...rest.filter((id) => !carried(id))]
}

export function prependOlder(
  feed: ChatFeed,
  rows: LedgerRow[],
  from: number,
  earlier?: EarlierWork,
): ChatFeed {
  const fold = new FeedFold(emptyFeed())
  fold.startAt(from, earlier)
  for (const row of rows) fold.apply(row)
  const older = fold.finish()
  const merged: ChatFeed = {
    ...feed,
    from,
    earlierWork: older.earlierWork,
    items: mergeItems(feed, older),
    order: mergeOrder(feed, older),
    unsettled: mergeOpen(feed, older),
    scoped: mergeLists(older.scoped, feed.scoped),
    facts: mergeFacts(feed.facts, older.facts),
  }
  return { ...merged, order: placePlan(merged, older) }
}

function fullTool(item: ToolItem, body: Record<string, unknown>): ToolItem {
  const full = { ...item.body, diff: body.diff as string, output: body.output as string }
  return { ...item, body: full, fullSeq: undefined }
}

function fullText(item: TextItem, body: LedgerRow<'assistant_text'>['body']): TextItem {
  const whole = { ...item, fullSeq: undefined }
  if (body.index === -1) return retold({ ...whole, complete: body.text })
  return retold({ ...whole, chunks: { ...item.chunks, [body.index]: body.text } })
}

function fullItem(item: TranscriptItem, body: Record<string, unknown>): TranscriptItem {
  if (item.kind === 'tool') return fullTool(item, body)
  if (item.kind === TEXT) return fullText(item, body as never)
  if (item.kind === 'reasoning' || item.kind === 'user')
    return { ...item, text: body.text as string, fullSeq: undefined }
  if (item.kind === 'subagent')
    return { ...item, result: body.result as string, fullSeq: undefined }
  return item
}

export function fillFull(feed: ChatFeed, id: string, row: LedgerRow): ChatFeed {
  const item = feed.items.get(id)
  if (!item) return feed
  const next = fullItem(item, row.body as Record<string, unknown>)
  if (next === item) return feed
  const items = feed.items.edit()
  items.set(next)
  return { ...feed, items: items.finish() }
}
