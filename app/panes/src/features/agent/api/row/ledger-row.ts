import type { RowKind } from '@/features/agent/api/row/row-kind'
import type { RowBodies } from '@/features/agent/api/row/row-bodies'

export interface LedgerRow<K extends RowKind = RowKind> {
  chatId: string
  seq: number
  kind: K
  turnId?: string
  scope?: string
  at: string
  body: RowBodies[K]
  trimmed?: string[]
}
