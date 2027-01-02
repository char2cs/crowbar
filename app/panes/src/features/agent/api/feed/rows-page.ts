import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'

export interface RowsPage {
  rows: LedgerRow[]
  from: number
  more: boolean
  earlier?: EarlierWork
}
