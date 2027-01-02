import type { ItemBase } from '@/features/agent/stores/item/item-base'

export interface UserItem extends ItemBase {
  kind: 'user'
  text: string
  origin: 'crowbar' | 'provider' | 'harness' | 'note'
  requestId?: string
  fullSeq?: number
}
