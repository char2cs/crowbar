import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'

export type FeedFrame =
  | { type: 'row'; row: LedgerRow; from?: number }
  | { type: 'ready'; epoch: string }
  | { type: 'delta'; delta: FeedDelta }
  | { type: 'resync'; seq?: number }
