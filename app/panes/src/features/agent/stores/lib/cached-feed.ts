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

interface FeedCursor {
  seq: number
  from: number
  epoch: string
}

export interface CachedFeed {
  hostId: string
  chatId: string
  schema: number
  rows: Rows
  cursor: FeedCursor
  savedAt: number
}
