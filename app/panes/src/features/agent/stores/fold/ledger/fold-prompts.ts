import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import {
  endHoldFor,
  holdBehind,
  isQueued,
  leaveQueue,
} from '@/features/agent/stores/fold/ledger/fold-queue'
import { markerItemId, userItemId } from '@/features/agent/stores/item/transcript-items'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import type { PromptFact } from '@/features/agent/stores/prompt/prompt-fact'

const RETRACTED = 'retracted'
const MARKER = 'marker'

export function setPrompt(fold: FeedFold, requestId: string, fact: PromptFact) {
  fold.record('prompts')[requestId] = fact
}

export function applyUserMessage(fold: FeedFold, row: LedgerRow<'user_message'>) {
  const { requestId, text, origin, delivery, retryOf } = row.body
  const id = userItemId(requestId, row.seq)
  fold.put({
    kind: 'user',
    id,
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    text,
    origin,
    requestId,
    fullSeq: row.trimmed?.includes('text') ? row.seq : undefined,
  })
  fold.place(id, '')
  if (fold.facts.decidedAsks.length > 0) fold.set('decidedAsks', [])
  if (!requestId) return
  leaveQueue(fold, requestId)
  endHoldFor(fold, retryOf)
  if (retryOf && fold.facts.prompts[retryOf]?.state === 'refused') {
    setPrompt(fold, retryOf, { state: 'retried', by: requestId })
  }
  const runningTurn = fold.facts.running?.turnId
  const fact: PromptFact =
    row.turnId && runningTurn === row.turnId
      ? { state: 'delivered', turnId: row.turnId }
      : { state: 'pending', seq: row.seq, ...(delivery === 'restart' && { launch: true }) }
  setPrompt(fold, requestId, fact)
}

const settledFact = (reason: string | undefined): PromptFact => ({
  state: 'settled',
  ...(reason === 'provider_builtin' && { builtin: true }),
})

export function applyPromptSettled(fold: FeedFold, row: LedgerRow<'prompt_settled'>) {
  const { requestId, consumed, reason } = row.body
  if (isQueued(fold, requestId)) {
    leaveQueue(fold, requestId)
    return setPrompt(fold, requestId, { state: RETRACTED })
  }
  if (consumed) {
    setPrompt(fold, requestId, settledFact(reason))
    return
  }
  if (reason === RETRACTED) {
    setPrompt(fold, requestId, { state: RETRACTED })
    fold.unplace(userItemId(requestId, row.seq))
    return
  }
  setPrompt(fold, requestId, { state: 'refused', reason })
  holdBehind(fold, requestId, reason)
}

export function retractTurn(fold: FeedFold, row: LedgerRow<'turn_ended'>) {
  const running = fold.facts.running
  const turn = row.turnId ?? ''
  if (row.body.reason !== RETRACTED || !turn) return
  if (!running || running.turnId !== row.turnId) return
  if (!running.requestId) return
  const { requestId } = running
  if (fold.facts.output[turn]) {
    setPrompt(fold, requestId, { state: RETRACTED, turnId: turn })
    return
  }
  setPrompt(fold, requestId, { state: RETRACTED })
  fold.record('traceless')[turn] = { requestId, marker: markerItemId(row.seq) }
  fold.unplace(userItemId(requestId, row.seq))
}

export function reviveTurn(fold: FeedFold, turn: string) {
  const lost = fold.facts.traceless[turn]
  if (!lost) return
  delete fold.record('traceless')[turn]
  setPrompt(fold, lost.requestId, { state: 'delivered', turnId: turn })
  fold.place(userItemId(lost.requestId, 0), '')
  if (fold.item(lost.marker)) fold.place(lost.marker, '')
}

const PILL_MARKERS = [
  'compaction_ended',
  'provider_switched',
  'model_changed',
  'effort_changed',
  'legacy_unreadable',
  'from_record',
  'session_conflict',
  'warning',
]
const LAUNCH_ORDER = ['provider_switched', 'model_changed', 'effort_changed']
const COMPACT_COMMAND = '/compact'

const STAMP = /\b(cf-ray|request[ _-]?id)\s*[:=]\s*[\w-]+/gi

const sameWarning = (detail: string | undefined) => (detail ?? '').replace(STAMP, '$1')

export function warningShown(fold: FeedFold, detail: string | undefined) {
  const said = sameWarning(detail)
  return fold.placedOrder.some((id) => {
    const item = fold.item(id)
    return item?.kind === MARKER && item.marker === 'warning' && sameWarning(item.detail) === said
  })
}

function joinLaunch(fold: FeedFold, drawn: string) {
  const order = fold.placedOrder
  const at = order.lastIndexOf(drawn)
  const head = fold.item<MarkerItem>(order[at - 1] ?? '')
  const item = fold.item<MarkerItem>(drawn)
  if (!item || head?.kind !== MARKER) return
  if (!LAUNCH_ORDER.includes(head.marker)) return
  const parts = (head.parts ?? [{ marker: head.marker, detail: head.detail }])
    .filter((part) => part.marker !== item.marker)
    .concat({ marker: item.marker, detail: item.detail })
    .sort((a, b) => LAUNCH_ORDER.indexOf(a.marker) - LAUNCH_ORDER.indexOf(b.marker))
  fold.put({ ...head, parts })
  fold.unplace(drawn)
}

function absorbLostSession(fold: FeedFold, drawn: string) {
  const order = fold.placedOrder
  const head = fold.item<MarkerItem>(order[order.lastIndexOf(drawn) - 1] ?? '')
  if (head?.kind === MARKER && head.marker === 'session_lost') fold.unplace(head.id)
}

function absorbCompactCommand(fold: FeedFold, drawn: string) {
  const order = fold.placedOrder
  const head = fold.item(order[order.lastIndexOf(drawn) - 1] ?? '')
  const item = fold.item<MarkerItem>(drawn)
  if (!item || head?.kind !== 'user') return
  if (head.text.trim() !== COMPACT_COMMAND) return
  fold.put({ ...item, command: COMPACT_COMMAND })
  fold.unplace(head.id)
}

function newestPendingLaunch(fold: FeedFold): string | undefined {
  let newest = -1
  let carried: string | undefined
  for (const [requestId, fact] of Object.entries(fold.facts.prompts)) {
    if (fact.state !== 'pending' || !fact.launch) continue
    if (fact.seq < newest) continue
    newest = fact.seq
    carried = userItemId(requestId, fact.seq)
  }
  return carried
}

export function divider(fold: FeedFold, kind: string, draw: () => string) {
  if (!PILL_MARKERS.includes(kind)) return
  const carried = newestPendingLaunch(fold)
  const launch = LAUNCH_ORDER.includes(kind)
  const moved = launch && carried !== undefined && fold.placed(carried) ? carried : undefined
  if (moved) fold.unplace(moved)
  const drawn = draw()
  if (launch) joinLaunch(fold, drawn)
  if (kind === 'from_record') absorbLostSession(fold, drawn)
  if (kind === 'compaction_ended') absorbCompactCommand(fold, drawn)
  if (moved) fold.place(moved, '')
}
