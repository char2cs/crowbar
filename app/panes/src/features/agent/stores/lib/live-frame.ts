import type { FeedFrame } from '@/features/agent/api/chat-rows'

export type LiveFrame = Extract<FeedFrame, { type: 'row' | 'delta' }>
