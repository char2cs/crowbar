import type { ItemBase } from '@/features/agent/stores/lib/item-base'

export interface TextItem extends ItemBase {
  kind: 'text'
  messageId: string
  chunks: Record<number, string>
  finalIndex?: number
  complete?: string
  text: string
  settled: boolean
  phase: '' | 'commentary'
  reply?: string
}
