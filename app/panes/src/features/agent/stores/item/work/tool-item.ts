import type { ItemBase } from '@/features/agent/stores/item/item-base'
import type { ToolStatus } from '@/features/agent/stores/item/status/tool-status'
import type { ToolCallBody } from '@/features/agent/api/row/tool-call-body'
import type { ToolFamily } from '@/features/agent/transcript/lib/tool/tool-family'

export interface ToolItem extends ItemBase {
  kind: 'tool'
  toolId: string
  scope: string
  body: ToolCallBody
  status: ToolStatus
  family: ToolFamily
  askId?: string
  askNote?: string
  fullSeq?: number
}
