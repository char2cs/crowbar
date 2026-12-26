import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { emptyFeed, FeedFold } from '@/features/agent/stores/fold/feed-fold'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'

const RECORDS = [
  ...['prompts', 'subagentScopes', 'pendingScopes', 'plan', 'output', 'traceless'],
  ...['efforts', 'providers', 'models', 'calls'],
] as const satisfies readonly (keyof TurnFacts)[]

function mergeFacts(held: TurnFacts, older: TurnFacts): TurnFacts {
  const facts = { ...held }
  for (const key of RECORDS) Object.assign(facts, { [key]: { ...older[key], ...held[key] } })
  facts.shells = [...new Set([...older.shells, ...held.shells])]
  return facts
}

export function prependOlder(feed: ChatFeed, rows: LedgerRow[], from: number): ChatFeed {
  const fold = new FeedFold(emptyFeed())
  fold.startAt(from)
  for (const row of rows) fold.apply(row)
  const older = fold.finish()
  const items = feed.items.edit()
  for (const item of older.items.all()) if (!items.get(item.id)) items.set(item)
  const placed = new Set(feed.order)
  const scoped = { ...older.scoped, ...feed.scoped }
  return {
    ...feed,
    from,
    items: items.finish(),
    order: [...older.order.filter((id) => !placed.has(id)), ...feed.order],
    scoped,
    facts: mergeFacts(feed.facts, older.facts),
  }
}

function fullTool(item: ToolItem, body: Record<string, unknown>): ToolItem {
  const full = { ...item.body, diff: body.diff as string, output: body.output as string }
  return { ...item, body: full, fullSeq: undefined }
}

function fullItem(item: TranscriptItem, body: Record<string, unknown>): TranscriptItem {
  if (item.kind === 'tool') return fullTool(item, body)
  if (item.kind === 'reasoning') return { ...item, text: body.text as string, fullSeq: undefined }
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
