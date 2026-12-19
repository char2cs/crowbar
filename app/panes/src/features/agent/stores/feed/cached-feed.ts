<<<<<<< HEAD:app/panes/src/features/agent/stores/lib/cached-feed.ts
import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
=======
import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/stores/feed/cached-feed.ts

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
