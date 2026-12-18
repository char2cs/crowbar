import type { LedgerRow } from '@/features/agent/api/ledger-row'

export interface RowsPage {
  rows: LedgerRow[]
  from: number
  more: boolean
}
