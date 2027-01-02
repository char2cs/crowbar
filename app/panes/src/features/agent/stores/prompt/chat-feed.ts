import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'
import type { ItemMap } from '@/features/agent/stores/item/item-map'

export interface ChatFeed {
  status: 'connecting' | 'live' | 'error'
  error?: string
  older?: 'missing'
  epoch: string
  seq: number
  from: number
  earlierWork?: EarlierWork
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
