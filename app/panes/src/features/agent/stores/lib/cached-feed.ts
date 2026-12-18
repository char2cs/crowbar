import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import type { ChatFeed } from '@/features/agent/stores/lib/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/lib/transcript-item'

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
