import type { PlanItem } from '@/features/agent/api/plan-item'
import type { AskItem } from '@/features/agent/stores/lib/ask-item'
import type { ChatFeed } from '@/features/agent/stores/lib/chat-feed'

export interface ComposerFacts {
  status?: ChatFeed['status']
  working: boolean
  compacting: boolean
  plan?: PlanItem[]
  asks: AskItem[]
  latestEffort: string
  empty: boolean
}
