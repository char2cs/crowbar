import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import {
  divider,
  retractTurn,
  setPrompt,
  warningShown,
} from '@/features/agent/stores/fold/ledger/fold-prompts'
import { settleRound } from '@/features/agent/stores/fold/ledger/fold-rounds'
import { stopShells } from '@/features/agent/stores/fold/ledger/fold-shells'
import {
  endPlan,
  endSubagents,
  interruptSubagents,
} from '@/features/agent/stores/fold/ledger/fold-subagents'
import { TEXT } from '@/features/agent/stores/fold/text-fold'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import type { MarkerName } from '@/features/agent/stores/item/dialogue/marker-name'
import type { ToolStatus } from '@/features/agent/stores/item/status/tool-status'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { markerItemId } from '@/features/agent/stores/item/transcript-items'

export const MARKER = 'marker'
const RUNNING = 'running'

export const isUnsettled = (item: TranscriptItem) =>
  (item.kind === TEXT && !item.settled) || (item.kind === 'tool' && item.status === RUNNING)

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

export const applyTurnStarted = (fold: FeedFold, row: LedgerRow<'turn_started'>) => {
  if (row.scope || !row.turnId) return
  const { requestId, provider } = row.body
  fold.set('running', { turnId: row.turnId, requestId, startedAt: row.at, seq: row.seq })
  fold.set('ran', true)
  if (requestId) setPrompt(fold, requestId, { state: 'delivered', turnId: row.turnId })
  if (provider) fold.record('providers')[row.turnId] = provider
  if (fold.facts.model) fold.record('models')[row.turnId] = fold.facts.model
}

export const applyRunnerStarted = (fold: FeedFold, row: LedgerRow<'runner_started'>) => {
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

export const applyTurnEnded = (fold: FeedFold, row: LedgerRow<'turn_ended'>) => {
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

export const applyTurnFailed = (fold: FeedFold, row: LedgerRow<'turn_failed'>) => {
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

export const applyRunnerExited = (fold: FeedFold, row: LedgerRow<'runner_exited'>) => {
  const { reason } = row.body
  endTurn(fold, null)
  interruptSubagents(fold, row)
  stopShells(fold, row)
  if (!row.scope && reason === 'spawn_failed') {
    marker(fold, row, { name: 'runner_exited', detail: row.body.detail, reason })
  }
}

export const applySessionLost = (fold: FeedFold, row: LedgerRow<'session_lost'>) => {
  if (row.scope) return
  marker(fold, row, {
    name: 'session_lost',
    detail: row.body.provider,
    reason: row.body.reason,
    extra: { chat: row.body.movedTo },
  })
}

export const applyMarker = (fold: FeedFold, row: LedgerRow<'marker'>) => {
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
