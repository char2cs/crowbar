import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'

export type FeedFrame =
  | { type: 'row'; row: LedgerRow; from?: number; earlier?: EarlierWork }
  | { type: 'ready'; epoch: string }
  | { type: 'delta'; delta: FeedDelta }
  | { type: 'resync'; seq?: number }
