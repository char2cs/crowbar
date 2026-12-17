import type { PlanItem } from '@/features/agent/api/chat-rows'
import type { AskItem, ChatFeed } from '@/features/agent/stores/lib/transcript-items'

export interface ComposerFacts {
  status?: ChatFeed['status']
  working: boolean
  compacting: boolean
  plan?: PlanItem[]
  asks: AskItem[]
  latestEffort: string
  empty: boolean
}
