import type { CachedFeedRecord } from '@/lib/persistence/cached-feed-record'
import type { ChatFeed, TranscriptItem } from '@/features/agent/stores/lib/transcript-items'

type Rows = Omit<
  ChatFeed,
  | 'status'
  | 'error'
  | 'epoch'
  | 'seq'
  | 'from'
  | 'items'
  | 'grouping'
  | 'liveTail'
  | 'live'
  | 'liveN'
> & { items: TranscriptItem[] }

export interface CachedFeed extends CachedFeedRecord {
  rows: Rows
}
