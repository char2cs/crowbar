import type { MoveBody } from '@/features/agent/api/chat/move-body'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { moveItemId } from '@/features/agent/stores/item/transcript-items'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'

function drawn(fold: FeedFold, move: MoveBody): boolean {
  if (move.toDir && !move.fromDir) return false
  return move.phase !== 'requested' || fold.ranBefore
}

export function applyMove(fold: FeedFold, row: LedgerRow<'move'>) {
  if (row.scope) return
  const id = moveItemId(row.body.requestId)
  const move = { ...fold.item<MarkerItem>(id)?.move, ...row.body }
  fold.put({
    kind: 'marker',
    id,
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    marker: 'move',
    move,
  })
  fold.unplace(id)
  if (drawn(fold, move)) fold.place(id, '')
}
