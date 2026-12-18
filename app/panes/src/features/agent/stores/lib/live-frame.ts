import type { FeedFrame } from '@/features/agent/api/feed-frame'

export type LiveFrame = Extract<FeedFrame, { type: 'row' | 'delta' }>
