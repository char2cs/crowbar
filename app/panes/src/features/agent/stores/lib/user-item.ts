import type { ItemBase } from '@/features/agent/stores/lib/item-base'

export interface UserItem extends ItemBase {
  kind: 'user'
  text: string
  origin: 'crowbar' | 'provider' | 'harness' | 'note'
  requestId?: string
}
