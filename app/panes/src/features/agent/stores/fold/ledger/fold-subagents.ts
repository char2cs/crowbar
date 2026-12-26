import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { planItemId, subagentItemId } from '@/features/agent/stores/item/transcript-items'
import type { PlanSnapshotItem } from '@/features/agent/stores/item/dialogue/plan-snapshot-item'
import type { ReasoningItem } from '@/features/agent/stores/item/dialogue/reasoning-item'
import type { SubagentItem } from '@/features/agent/stores/item/work/subagent-item'
import type { SubagentStatus } from '@/features/agent/stores/item/status/subagent-status'

const STARTING = 'starting'
const RUNNING = 'running'
const FAILED = 'failed'
const INTERRUPTED = 'interrupted'
const SUBAGENT = 'subagent'
const PLAN = 'plan'
const PENDING_SCOPES = 'pendingScopes'

const EDGES: Partial<Record<SubagentStatus, SubagentStatus[]>> = {
  [STARTING]: [RUNNING, FAILED, 'abandoned', INTERRUPTED],
  [RUNNING]: ['done', FAILED, INTERRUPTED],
  done: [RUNNING],
  [FAILED]: [RUNNING],
  [INTERRUPTED]: [RUNNING],
}

const live = (status: SubagentStatus) => status === STARTING || status === RUNNING

type Apply<K extends RowKind> = (fold: FeedFold, row: LedgerRow<K>) => void
type SubagentRow = LedgerRow<'subagent'>
type PlanRow = LedgerRow<'plan'>

function putCard(fold: FeedFold, card: SubagentItem) {
  fold.put(card)
  const ids = fold.facts.liveSubagents
  if (!live(card.status)) {
    dropLive(fold, card.id)
    return
  }
  if (!ids.includes(card.id)) fold.set('liveSubagents', [...ids, card.id])
}

function dropLive(fold: FeedFold, id: string) {
  const kept = fold.facts.liveSubagents.filter((other) => other !== id)
  if (kept.length !== fold.facts.liveSubagents.length) fold.set('liveSubagents', kept)
}

function moveTo(fold: FeedFold, card: SubagentItem, to: SubagentStatus, at: string) {
  if (!EDGES[card.status]?.includes(to)) return
  putCard(fold, { ...card, status: to, endedAt: live(to) ? card.endedAt : at })
}

function newCard(
  row: LedgerRow,
  key: string,
  status: SubagentStatus,
  fields: Partial<SubagentItem>,
): SubagentItem {
  return {
    kind: SUBAGENT,
    id: subagentItemId(key),
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    title: '',
    type: '',
    status,
    parentWaiting: false,
    startedAt: row.at,
    ...fields,
  }
}

const cardOf = (fold: FeedFold, scope: string) => {
  const id = fold.facts.subagentScopes[scope]
  return id ? fold.item<SubagentItem>(id) : undefined
}

export function openSpawn(fold: FeedFold, row: LedgerRow, toolId: string, title?: string) {
  const known = fold.item<SubagentItem>(subagentItemId(toolId))
  if (known) {
    if (!known.title && title) fold.put({ ...known, title })
    return
  }
  putCard(fold, newCard(row, toolId, STARTING, { spawnToolId: toolId, title: title ?? '' }))
  fold.place(subagentItemId(toolId), row.scope ?? '')
}

export function addressSubagent(fold: FeedFold, row: LedgerRow<'tool_call'>) {
  const card = cardOf(fold, row.body.addressesScope ?? '')
  const waiting = row.body.phase === 'pre'
  if (card && card.parentWaiting !== waiting) fold.put({ ...card, parentWaiting: waiting })
}

function rebind(
  fold: FeedFold,
  announced: SubagentItem,
  spawned: SubagentItem | undefined,
  spawnToolId: string,
) {
  fold.put({ ...announced, spawnToolId, title: announced.title || spawned?.title || '' })
  if (!spawned) return
  fold.unplace(spawned.id)
  dropLive(fold, spawned.id)
}

function bind(fold: FeedFold, row: SubagentRow, scope: string, spawnToolId: string) {
  const spawned = fold.item<SubagentItem>(subagentItemId(spawnToolId))
  const announced = cardOf(fold, scope)
  if (announced && announced.id !== subagentItemId(spawnToolId)) {
    rebind(fold, announced, spawned, spawnToolId)
    return
  }
  const pending = fold.facts.pendingScopes[scope]
  if (pending) delete fold.record(PENDING_SCOPES)[scope]
  const base =
    spawned ?? newCard(row, spawnToolId, RUNNING, { spawnToolId, title: row.body.title ?? '' })
  const card: SubagentItem = {
    ...base,
    scope,
    type: base.type || row.body.type || pending?.type || '',
    title: base.title || pending?.title || '',
  }
  fold.record('subagentScopes')[scope] = card.id
  putCard(fold, card.status === STARTING ? { ...card, status: RUNNING } : card)
  if (!spawned) fold.place(card.id, '')
}

function announce(fold: FeedFold, row: SubagentRow, scope: string) {
  const { type, title } = row.body
  const known = cardOf(fold, scope)
  if (known) {
    const named = { ...known, type: known.type || type || '', title: known.title || title || '' }
    fold.put(named)
    resume(fold, scope)
    return
  }
  const unbound = fold.facts.liveSubagents.some(
    (id) => fold.item<SubagentItem>(id)?.status === STARTING,
  )
  if (unbound) {
    fold.record(PENDING_SCOPES)[scope] = { type, title }
    return
  }
  claim(fold, row, scope, { type, title })
}

function claim(
  fold: FeedFold,
  row: LedgerRow,
  scope: string,
  fields: { type?: string; title?: string },
) {
  const card = newCard(row, scope, RUNNING, {
    scope,
    type: fields.type ?? '',
    title: fields.title ?? '',
  })
  fold.record('subagentScopes')[scope] = card.id
  putCard(fold, card)
  fold.place(card.id, '')
}

function resume(fold: FeedFold, scope: string) {
  const card = cardOf(fold, scope)
  if (!card || !EDGES[card.status]?.includes(RUNNING)) return
  putCard(fold, {
    ...card,
    status: RUNNING,
    endedAt: undefined,
    result: undefined,
    fullSeq: undefined,
  })
}

function finish(fold: FeedFold, row: SubagentRow) {
  const { status, result, usage, spawnToolId } = row.body
  const card = row.scope
    ? cardOf(fold, row.scope)
    : fold.item<SubagentItem>(subagentItemId(spawnToolId ?? ''))
  if (!card) return
  const to: SubagentStatus = status === FAILED || status === INTERRUPTED ? status : 'done'
  const moved = EDGES[card.status]?.includes(to)
  putCard(fold, {
    ...card,
    status: moved ? to : card.status,
    endedAt: moved ? row.at : card.endedAt,
    result: card.result || result,
    fullSeq: card.result ? card.fullSeq : row.trimmed?.includes('result') ? row.seq : undefined,
    usage: card.usage ?? usage,
  })
}

function bindSpawned(fold: FeedFold, row: SubagentRow, scope: string, spawnToolId?: string) {
  if (spawnToolId) bind(fold, row, scope, spawnToolId)
}

function applyStart(fold: FeedFold, row: SubagentRow, scope: string, spawnToolId?: string) {
  if (!scope) {
    if (spawnToolId) openSpawn(fold, row, spawnToolId, row.body.title)
    return
  }
  if (spawnToolId) {
    bind(fold, row, scope, spawnToolId)
    return
  }
  announce(fold, row, scope)
}

export const applySubagent = (fold: FeedFold, row: SubagentRow) => {
  const { phase, spawnToolId } = row.body
  const scope = row.scope ?? ''
  if (phase === 'start') applyStart(fold, row, scope, spawnToolId)
  if (phase === 'bound' && scope) bindSpawned(fold, row, scope, spawnToolId)
  if (phase === 'resume' && scope) resume(fold, scope)
  if (phase === 'stop' || phase === 'result') finish(fold, row)
}

export function endSubagents(fold: FeedFold, row: LedgerRow) {
  for (const id of fold.facts.liveSubagents) {
    const card = fold.item<SubagentItem>(id)
    if (card) moveTo(fold, card, 'abandoned', row.at)
  }
  for (const [scope, pending] of Object.entries(fold.facts.pendingScopes)) {
    delete fold.record(PENDING_SCOPES)[scope]
    claim(fold, row, scope, pending)
  }
}

export function interruptSubagents(fold: FeedFold, row: LedgerRow) {
  for (const id of fold.facts.liveSubagents) {
    const card = fold.item<SubagentItem>(id)
    if (card) moveTo(fold, card, INTERRUPTED, row.at)
  }
}

export const applyReasoning: Apply<'reasoning'> = (fold, row) => {
  if (row.scope) return
  const { messageId, text } = row.body
  const id = messageId ? `r:${row.turnId ?? ''}:${messageId}` : `r:${row.seq}`
  const running = fold.facts.running
  const item: ReasoningItem = {
    kind: 'reasoning',
    id,
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    text,
    fullSeq: row.trimmed?.includes('text') ? row.seq : undefined,
    startedAt: running && running.turnId === row.turnId ? running.startedAt : row.at,
    endedAt: row.at,
  }
  fold.put(item)
  if (!fold.placed(id)) fold.placeAbove(id, row.turnId ?? '')
}

export function notePlan(fold: FeedFold, row: PlanRow) {
  if (row.scope || !row.turnId) return
  const id = planItemId(row.turnId)
  const snapshot: PlanSnapshotItem = {
    kind: PLAN,
    id,
    seq: fold.item(id)?.seq ?? row.seq,
    turnId: row.turnId,
    at: row.at,
    items: fold.facts.plan[''] ?? [],
  }
  fold.put(snapshot)
}

export function endPlan(fold: FeedFold, turnId: string) {
  const id = planItemId(turnId)
  if (fold.item(id) && !fold.placed(id)) fold.place(id, '')
  if (!fold.facts.plan['']) return
  const { '': _ended, ...rest } = fold.facts.plan
  fold.set(PLAN, rest)
}
