import type { ItemBase } from '@/features/agent/stores/item/item-base'

export interface ReasoningItem extends ItemBase {
  kind: 'reasoning'
  text: string
  fullSeq?: number
  startedAt: string
  endedAt: string
}
