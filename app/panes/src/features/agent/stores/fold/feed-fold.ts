import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import { applyDelta, fuller, textOf } from '@/features/agent/stores/fold/fold-live'
import {
  applyPromptSettled,
  applyUserMessage,
  divider,
  retractTurn,
  reviveTurn,
  setPrompt,
  warningShown,
} from '@/features/agent/stores/fold/ledger/fold-prompts'
import {
  applyAsk,
  applyAskResolved,
  applyToolCall,
  markOutput,
} from '@/features/agent/stores/fold/ledger/fold-tools'
import {
  applyReasoning,
  applySubagent,
  endSubagents,
  interruptSubagents,
  notePlan,
  endPlan,
} from '@/features/agent/stores/fold/ledger/fold-subagents'
import { ItemMap } from '@/features/agent/stores/item/item-map'
import { placeMessage, settleRound } from '@/features/agent/stores/fold/ledger/fold-rounds'
import { applyShell, stopShells } from '@/features/agent/stores/fold/ledger/fold-shells'
import { applyMove } from '@/features/agent/stores/fold/ledger/fold-moves'
import {
  liveKey,
  markerItemId,
  textItemId,
  upsertPlan,
} from '@/features/agent/stores/item/transcript-items'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import type { MarkerName } from '@/features/agent/stores/item/dialogue/marker-name'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import type { ToolStatus } from '@/features/agent/stores/item/status/tool-status'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'
import { regroups } from '@/features/agent/transcript/lib/layout/work-groups'

const USER = 'user'
const MARKER = 'marker'
const TEXT = 'text'
const RUNNING = 'running'

type ItemDraft = ReturnType<ItemMap['edit']>
type TextRow = LedgerRow<'assistant_text'>

const emptyFacts: TurnFacts = {
  running: null,
  prompts: {},
  compacting: false,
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
  private grouping: number

  constructor(private readonly base: ChatFeed) {
    this.seq = base.seq
    this.from = base.from
    this.grouping = base.grouping
  }

  startAt(from: number) {
    if (this.seq !== 0) return
    this.seq = from
    this.from = from
  }

  apply(row: LedgerRow) {
    if (row.seq !== this.seq + 1) return
    const apply = appliers[row.kind] as Apply<RowKind> | undefined
    apply?.(this, row)
    this.seq = row.seq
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

const isUnsettled = (item: TranscriptItem) =>
  (item.kind === TEXT && !item.settled) || (item.kind === 'tool' && item.status === RUNNING)

type Apply<K extends RowKind> = (fold: FeedFold, row: LedgerRow<K>) => void

interface MarkerSpec {
  name: MarkerName
  detail?: string
  reason?: string
  extra?: Pick<MarkerItem, 'chat' | 'records' | 'failureKind'>
}

function marker(fold: FeedFold, row: LedgerRow, spec: MarkerSpec) {
  const id = markerItemId(row.seq)
  const { seq, turnId, at } = row
  const { name, detail, reason, extra } = spec
  fold.put({ kind: MARKER, id, seq, turnId, at, marker: name, detail, reason, ...extra })
  fold.place(id, '')
  return id
}

function settleItem(
  item: TranscriptItem,
  turnId: string | null,
  ended: ToolStatus,
): TranscriptItem | undefined {
  if (item.kind === TEXT) return { ...item, settled: true }
  if (item.kind === 'tool' && turnId !== null) return { ...item, status: ended }
  return undefined
}

function settleOpen(fold: FeedFold, turn: string, turnId: string | null, ended: ToolStatus) {
  const still: string[] = []
  for (const id of fold.openIn(turn)) {
    const item = fold.item(id)
    if (!item || !isUnsettled(item)) continue
    const settled = settleItem(item, turnId, ended)
    if (settled) fold.put(settled)
    if (!settled) still.push(id)
  }
  fold.setOpen(turn, still)
}

function endTurn(fold: FeedFold, turnId: string | null, ended: ToolStatus = 'abandoned') {
  for (const turn of turnId === null ? fold.openTurns : [turnId])
    settleOpen(fold, turn, turnId, ended)
}

const applyTurnStarted: Apply<'turn_started'> = (fold, row) => {
  if (row.scope || !row.turnId) return
  const { requestId, provider } = row.body
  fold.set('running', { turnId: row.turnId, requestId, startedAt: row.at, seq: row.seq })
  if (requestId) setPrompt(fold, requestId, { state: 'delivered', turnId: row.turnId })
  if (provider) fold.record('providers')[row.turnId] = provider
  if (fold.facts.model) fold.record('models')[row.turnId] = fold.facts.model
}

const applyRunnerStarted: Apply<'runner_started'> = (fold, row) => {
  if (!row.scope) {
    interruptSubagents(fold, row)
    stopShells(fold, row)
  }
  fold.set('provider', row.body.provider)
  fold.set('model', row.body.launchModel)
}

function closeRunning(fold: FeedFold, turnId: string | undefined) {
  if (fold.facts.running && fold.facts.running.turnId === turnId) fold.set('running', null)
}

const applyTurnEnded: Apply<'turn_ended'> = (fold, row) => {
  if (row.scope || !row.turnId) return
  const ending = fold.facts.running?.turnId === row.turnId
  settleRound(fold, row.turnId)
  retractTurn(fold, row)
  closeRunning(fold, row.turnId)
  if (row.body.effort) fold.record('efforts')[row.turnId] = row.body.effort
  fold.placeLive(row.turnId, row.at)
  const interrupted = row.body.status === 'interrupted'
  endTurn(fold, row.turnId, interrupted ? 'interrupted' : 'abandoned')
  endPlan(fold, row.turnId)
  endSubagents(fold, row)
  if (interrupted && ending)
    marker(fold, row, { name: 'turn_interrupted', reason: row.body.reason })
}

const applyTurnFailed: Apply<'turn_failed'> = (fold, row) => {
  if (row.scope || !row.turnId) return
  settleRound(fold, row.turnId)
  closeRunning(fold, row.turnId)
  endTurn(fold, row.turnId)
  endPlan(fold, row.turnId)
  endSubagents(fold, row)
  const providers = fold.record('providers')
  if (!providers[row.turnId] && fold.facts.provider) providers[row.turnId] = fold.facts.provider
  marker(fold, row, {
    name: 'turn_failed',
    detail: row.body.detail,
    reason: row.body.reason,
    extra: { failureKind: row.body.kind },
  })
}

const applyRunnerExited: Apply<'runner_exited'> = (fold, row) => {
  const { reason } = row.body
  endTurn(fold, null)
  interruptSubagents(fold, row)
  stopShells(fold, row)
  if (!row.scope && reason === 'spawn_failed') {
    marker(fold, row, { name: 'runner_exited', detail: row.body.detail, reason })
  }
}

const applySessionLost: Apply<'session_lost'> = (fold, row) => {
  if (row.scope) return
  marker(fold, row, {
    name: 'session_lost',
    detail: row.body.provider,
    reason: row.body.reason,
    extra: { chat: row.body.movedTo },
  })
}

const applyMarker: Apply<'marker'> = (fold, row) => {
  const { kind, detail, owner, records } = row.body
  if (kind === 'compaction_started') fold.set('compacting', true)
  if (kind === 'compaction_ended') fold.set('compacting', false)
  if (kind === 'model_changed' && !row.scope) fold.set('model', detail ?? '')
  if (kind === 'warning' && warningShown(fold, detail)) return
  if (row.scope) return
  divider(fold, kind, () =>
    marker(fold, row, { name: kind, detail, extra: { chat: owner, records } }),
  )
}

function joinedReply(fold: FeedFold, turnId: string | undefined, item: TextItem) {
  if (!item.reply || item.reply === item.messageId) return undefined
  const target = fold.item<TextItem>(textItemId(turnId, item.reply))
  const agree = target && (target.text.startsWith(item.text) || item.text.startsWith(target.text))
  return agree ? target : undefined
}

function startText(row: TextRow, id: string): TextItem {
  return {
    kind: TEXT,
    id,
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    messageId: row.body.messageId,
    chunks: {},
    text: '',
    settled: false,
    phase: '',
  }
}

function addChunk(item: TextItem, body: TextRow['body']) {
  const { index, final, text, phase } = body
  if (index === -1) {
    item.complete = fuller(item.complete ?? '', text)
    item.phase = phase || item.phase
    return
  }
  if (index in item.chunks) return
  item.chunks[index] = text
  if (final) item.finalIndex = index
}

function foldText(row: TextRow, id: string, known: TextItem | undefined): TextItem {
  const item: TextItem = known ? { ...known, chunks: { ...known.chunks } } : startText(row, id)
  item.reply ??= row.body.reply
  addChunk(item, row.body)
  const folded = textOf(item)
  item.text = folded.text
  item.settled = item.settled || folded.settled
  if (known && known.seq === 0) {
    item.seq = row.seq
    item.at = row.at
  }
  return item
}

function mergeIntoReply(fold: FeedFold, id: string, item: TextItem, target: TextItem) {
  const turn = item.turnId ?? ''
  fold.unplace(id)
  fold.setOpen(
    turn,
    fold.openIn(turn).filter((other) => other !== id),
  )
  if (item.settled) fold.put({ ...target, text: fuller(target.text, item.text) })
}

const applyAssistantText: Apply<'assistant_text'> = (fold, row) => {
  const id = textItemId(row.turnId, row.body.messageId)
  const known = fold.item<TextItem>(id)
  const item = foldText(row, id, known)
  fold.put(item)
  markOutput(fold, row)
  const target = joinedReply(fold, row.turnId, item)
  if (target) {
    mergeIntoReply(fold, id, item, target)
    return
  }
  const needsPlacing = !known || (known.seq === 0 && !fold.placed(id))
  if (needsPlacing) placeMessage(fold, row, id)
}

const applyPlan: Apply<'plan'> = (fold, row) => {
  const scope = row.scope ?? ''
  const { op, items } = row.body
  const current = fold.facts.plan[scope] ?? []
  fold.set('plan', {
    ...fold.facts.plan,
    [scope]: op === 'replace' ? items : upsertPlan(current, items),
  })
  notePlan(fold, row)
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
