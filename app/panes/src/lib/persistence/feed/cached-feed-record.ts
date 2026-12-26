import type { CachedFeedCursor } from '@/lib/persistence/feed/cached-feed-cursor'

export interface CachedFeedRecord {
  hostId: string
  chatId: string
  schema: number
  rows: unknown
  cursor: CachedFeedCursor
  savedAt: number
}
