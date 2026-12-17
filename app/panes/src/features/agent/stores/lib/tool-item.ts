import type { ItemBase } from '@/features/agent/stores/lib/item-base'
import type { ToolStatus } from '@/features/agent/stores/lib/tool-status'
import type { ToolCallBody } from '@/features/agent/api/tool-call-body'
import type { ToolFamily } from '@/features/agent/transcript/lib/tool-family'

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
