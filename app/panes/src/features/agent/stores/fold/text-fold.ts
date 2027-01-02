import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { fuller, streamedWhole, textOf } from '@/features/agent/stores/fold/fold-live'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { placeMessage } from '@/features/agent/stores/fold/ledger/fold-rounds'
import { notePlan } from '@/features/agent/stores/fold/ledger/fold-subagents'
import { markOutput } from '@/features/agent/stores/fold/ledger/fold-tools'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import { textItemId, upsertPlan } from '@/features/agent/stores/item/transcript-items'

export const TEXT = 'text'

type TextRow = LedgerRow<'assistant_text'>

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

export function retold(item: TextItem): TextItem {
  const { text, settled } = textOf(item)
  return { ...item, text, settled: item.settled || settled }
}

function foldText(row: TextRow, id: string, known: TextItem | undefined): TextItem {
  const told: TextItem = known ? { ...known, chunks: { ...known.chunks } } : startText(row, id)
  told.reply ??= row.body.reply
  const whole = streamedWhole(told) && told.fullSeq === undefined
  addChunk(told, row.body)
  if (row.trimmed?.includes('text') && !whole) told.fullSeq = row.seq
  const item = retold(told)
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

export const applyAssistantText = (fold: FeedFold, row: LedgerRow<'assistant_text'>) => {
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

export const applyPlan = (fold: FeedFold, row: LedgerRow<'plan'>) => {
  const scope = row.scope ?? ''
  const { op, items } = row.body
  const current = fold.facts.plan[scope] ?? []
  fold.set('plan', {
    ...fold.facts.plan,
    [scope]: op === 'replace' ? items : upsertPlan(current, items),
  })
  notePlan(fold, row)
}
