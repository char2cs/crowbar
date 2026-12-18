import type { TurnFacts } from '@/features/agent/stores/lib/turn-facts'
import type { ItemMap } from '@/features/agent/stores/lib/item-map'

export interface ChatFeed {
  status: 'connecting' | 'live' | 'error'
  error?: string
  epoch: string
  seq: number
  from: number
  order: string[]
  grouping: number
  liveTail: string[]
  items: ItemMap
  live: Record<string, string>
  liveN: Record<string, number>
  liveReasoning: string | null
  scoped: Record<string, string[]>
  unsettled: Record<string, string[]>
  facts: TurnFacts
}
