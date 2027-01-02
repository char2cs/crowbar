import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'

export interface MessagePart {
  id: string
  text: string
  last: boolean
  seam?: 'above' | 'below' | 'both'
  item: TextItem
}
