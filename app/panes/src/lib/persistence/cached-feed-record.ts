export interface CachedFeedCursor {
  seq: number
  from: number
  epoch: string
}

export interface CachedFeedRecord {
  hostId: string
  chatId: string
  schema: number
  rows: unknown
  cursor: CachedFeedCursor
  savedAt: number
}
