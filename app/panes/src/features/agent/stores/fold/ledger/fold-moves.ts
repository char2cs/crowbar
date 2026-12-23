import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { moveItemId } from '@/features/agent/stores/item/transcript-items'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'

export function applyMove(fold: FeedFold, row: LedgerRow<'move'>) {
  if (row.scope) return
  const id = moveItemId(row.body.requestId)
  const asked = fold.item<MarkerItem>(id)?.move
  fold.put({
    kind: 'marker',
    id,
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    marker: 'move',
    move: { ...asked, ...row.body },
  })
  fold.unplace(id)
  fold.place(id, '')
}
