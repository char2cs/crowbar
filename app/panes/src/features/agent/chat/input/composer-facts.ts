import type { PlanItem } from '@/features/agent/api/row/plan-item'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'

export interface ComposerFacts {
  status?: ChatFeed['status']
  working: boolean
  compacting: boolean
  plan?: PlanItem[]
  asks: AskItem[]
  latestEffort: string
  empty: boolean
}
