import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'

export type Apply<K extends RowKind> = (fold: FeedFold, row: LedgerRow<K>) => void
