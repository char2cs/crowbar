import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import { applyDelta, fuller } from '@/features/agent/stores/fold/fold-live'
import {
  applyPromptSettled,
  applyUserMessage,
  reviveTurn,
} from '@/features/agent/stores/fold/ledger/fold-prompts'
import {
  applyAsk,
  applyAskResolved,
  applyToolCall,
} from '@/features/agent/stores/fold/ledger/fold-tools'
import { applyReasoning, applySubagent } from '@/features/agent/stores/fold/ledger/fold-subagents'
import { ItemMap } from '@/features/agent/stores/item/item-map'
import { applyShell } from '@/features/agent/stores/fold/ledger/fold-shells'
import { applyPromptQueued, applyQueue } from '@/features/agent/stores/fold/ledger/fold-queue'
import { applyMove } from '@/features/agent/stores/fold/ledger/fold-moves'
import { liveKey } from '@/features/agent/stores/item/transcript-items'
import { applyAssistantText, applyPlan } from '@/features/agent/stores/fold/text-fold'
import {
  MARKER,
  applyMarker,
  applyRunnerExited,
  applyRunnerStarted,
  applySessionLost,
  applyTurnEnded,
  applyTurnFailed,
  applyTurnStarted,
  isUnsettled,
} from '@/features/agent/stores/fold/turn-appliers'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'
import { regroups } from '@/features/agent/transcript/lib/layout/work-groups'

const USER = 'user'

type ItemDraft = ReturnType<ItemMap['edit']>

type Apply<K extends RowKind> = (fold: FeedFold, row: LedgerRow<K>) => void

const emptyFacts: TurnFacts = {
  running: null,
  prompts: {},
  compacting: false,
  ran: false,
  openAsks: [],
  decidedAsks: [],
  liveSubagents: [],
  shells: [],
  subagentScopes: {},
  pendingScopes: {},
  plan: {},
  stopping: null,
  output: {},
  traceless: {},
  efforts: {},
  providers: {},
  provider: '',
  model: '',
  models: {},
  calls: {},
  queue: [],
  hold: null,
}

export function emptyFeed(): ChatFeed {
  return {
    status: 'connecting',
    epoch: '',
    seq: 0,
    from: 0,
    order: [],
    grouping: 0,
    liveTail: [],
    items: ItemMap.empty,
    live: {},
    liveN: {},
    liveReasoning: null,
    scoped: {},
    unsettled: {},
    facts: emptyFacts,
  }
}

type FactRecord = {
  [K in keyof TurnFacts]: TurnFacts[K] extends Record<string, unknown> ? K : never
}[keyof TurnFacts]

export class FeedFold {
  private items: ItemDraft | null = null
  private order: string[] | null = null
  private liveTail: string[] | null = null
  private scoped: Record<string, string[]> | null = null
  private open: Record<string, string[]> | null = null
  private factsCopy: TurnFacts | null = null
  private readonly ownedScopes = new Set<string>()
  private readonly ownedFacts = new Set<FactRecord>()
  private seq: number
  private from: number
  private earlierWork: EarlierWork | undefined
  private grouping: number

  constructor(private readonly base: ChatFeed) {
    this.seq = base.seq
    this.from = base.from
    this.earlierWork = base.earlierWork
    this.grouping = base.grouping
  }

  get ranBefore(): boolean {
    return this.from > 0 || this.facts.ran
  }

  get reached(): number {
    return this.seq
  }

  startAt(from: number, earlier?: EarlierWork) {
    if (this.seq !== 0) return
    this.from = from
    this.earlierWork = earlier
  }

  apply(row: LedgerRow) {
    const carried = this.seq === 0 && row.seq <= this.from
    const follows = row.seq === Math.max(this.seq, this.from) + 1
    if (!carried && !follows) return
    const apply = appliers[row.kind] as Apply<RowKind> | undefined
    apply?.(this, row)
    if (follows) this.seq = row.seq
  }

  item<T extends TranscriptItem>(id: string): T | undefined {
    return (this.items ?? this.base.items).get(id) as T | undefined
  }

  put(item: TranscriptItem) {
    if (regroups(this.item(item.id), item)) this.grouping++
    this.items ??= this.base.items.edit()
    this.items.set(item)
  }

  get facts(): TurnFacts {
    return this.factsCopy ?? this.base.facts
  }

  set<K extends keyof TurnFacts>(key: K, value: TurnFacts[K]) {
    if (this.facts[key] === value) return
    this.factsCopy ??= { ...this.base.facts }
    this.factsCopy[key] = value
  }

  record<K extends FactRecord>(key: K): TurnFacts[K] {
    if (!this.ownedFacts.has(key)) {
      this.ownedFacts.add(key)
      this.set(key, { ...this.facts[key] })
    }
    return this.facts[key]
  }

  place(id: string, scope: string, before?: string) {
    if (scope) {
      this.scopeIds(scope).push(id)
      return false
    }
    const tail = this.liveTail ?? this.base.liveTail
    if (tail.includes(id)) this.liveTail = tail.filter((other) => other !== id)
    const item = this.item(id)
    const turn = item?.turnId ?? ''
    if (this.facts.traceless[turn]) {
      if (item?.kind === MARKER) return false
      reviveTurn(this, turn)
    }
    this.order ??= [...this.base.order]
    let at = before ? this.order.lastIndexOf(before) : -1
    const above = at >= 0
    if (!above) at = this.order.length
    at = this.lowerBelow(this.order, item, turn, at)
    this.order.splice(at, 0, id)
    const open = this.openIn(turn)
    const tracked = item !== undefined && isUnsettled(item)
    if (tracked && !open.includes(id)) this.setOpen(turn, [...open, id])
    return above
  }

  private scopeIds(scope: string): string[] {
    this.scoped ??= { ...this.base.scoped }
    const ids = this.scoped[scope] ?? []
    if (this.ownedScopes.has(scope)) return ids
    this.ownedScopes.add(scope)
    const own = [...ids]
    this.scoped[scope] = own
    return own
  }

  private lowerBelow(
    order: string[],
    item: TranscriptItem | undefined,
    turn: string,
    from: number,
  ): number {
    if (!item || turn === '') return from
    let at = from
    while (at > 0 && this.readsBelow(item, order[at - 1] ?? '')) at--
    return at
  }

  private awaitsDelivery(prev: TranscriptItem): boolean {
    if (prev.kind !== USER || !prev.requestId) return false
    return this.facts.prompts[prev.requestId]?.state === 'pending'
  }

  private readsBelow(item: TranscriptItem, above: string): boolean {
    const prev = this.item(above)
    if (!prev || prev.turnId === undefined) return false
    if (prev.turnId !== item.turnId) return item.kind !== USER && this.awaitsDelivery(prev)
    return prev.kind === MARKER && item.kind !== MARKER
  }

  placeLive(turn: string, at = '') {
    for (const id of this.liveTail ?? this.base.liveTail) {
      const item = this.item(id)
      if (item?.kind !== 'text' || item.turnId !== turn) continue
      const live = this.base.live[liveKey('answer', item.messageId)] ?? ''
      this.put({ ...item, text: fuller(item.text, live), at: item.at || at })
      this.record('output')[turn] = true
      this.place(id, '')
    }
  }

  placeAbove(id: string, turn: string) {
    this.order ??= [...this.base.order]
    const at = this.order.findIndex((other) => {
      const item = this.item(other)
      return item?.turnId === turn && item.kind !== USER
    })
    if (at < 0) {
      this.place(id, '')
      return
    }
    this.order.splice(at, 0, id)
  }

  placed(id: string) {
    return (this.order ?? this.base.order).includes(id)
  }

  get placedOrder(): readonly string[] {
    return this.order ?? this.base.order
  }

  unplace(id: string) {
    const at = (this.order ?? this.base.order).lastIndexOf(id)
    if (at < 0) return
    this.order ??= [...this.base.order]
    this.order.splice(at, 1)
  }

  openIn(turn: string): string[] {
    return (this.open ?? this.base.unsettled)[turn] ?? []
  }

  get openTurns(): string[] {
    return Object.keys(this.open ?? this.base.unsettled)
  }

  setOpen(turn: string, ids: string[]) {
    this.open ??= { ...this.base.unsettled }
    if (ids.length === 0) {
      delete this.open[turn]
      return
    }
    this.open[turn] = ids
  }

  finish(): ChatFeed {
    return {
      ...this.base,
      seq: this.seq,
      from: this.from,
      earlierWork: this.earlierWork,
      items: this.items?.finish() ?? this.base.items,
      order: this.order ?? this.base.order,
      grouping: this.grouping,
      liveTail: this.liveTail ?? this.base.liveTail,
      scoped: this.scoped ?? this.base.scoped,
      unsettled: this.open ?? this.base.unsettled,
      facts: this.factsCopy ?? this.base.facts,
    }
  }
}

const ignore: Apply<RowKind> = () => {}

const appliers: { [K in RowKind]: Apply<K> } = {
  user_message: applyUserMessage,
  turn_started: applyTurnStarted,
  prompt_settled: applyPromptSettled,
  turn_ended: applyTurnEnded,
  turn_failed: applyTurnFailed,
  session_bound: ignore,
  session_lost: applySessionLost,
  runner_started: applyRunnerStarted,
  runner_exited: applyRunnerExited,
  assistant_text: applyAssistantText,
  reasoning: applyReasoning,
  marker: applyMarker,
  tool_call: applyToolCall,
  ask: applyAsk,
  ask_resolved: applyAskResolved,
  subagent: applySubagent,
  plan: applyPlan,
  move: applyMove,
  shell: applyShell,
  prompt_queued: applyPromptQueued,
  queue: applyQueue,
}

export function applyRow(feed: ChatFeed, row: LedgerRow): ChatFeed {
  if (row.seq !== feed.seq + 1) return feed
  const fold = new FeedFold(feed)
  fold.apply(row)
  return fold.finish()
}

export function applyLive(feed: ChatFeed, delta: FeedDelta): ChatFeed {
  const next = applyDelta(feed, delta)
  if (!next.facts.traceless[delta.turnId] || !next.liveTail.length) return next
  const fold = new FeedFold(next)
  fold.placeLive(delta.turnId)
  return fold.finish()
}
