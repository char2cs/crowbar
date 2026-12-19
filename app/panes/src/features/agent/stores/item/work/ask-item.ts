import type { ItemBase } from '@/features/agent/stores/item/item-base'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { ToolFamily } from '@/features/agent/transcript/lib/tool/tool-family'

export interface AskItem extends ItemBase {
  kind: 'ask'
  scope: string
  choice: AgentChoice
  toolTarget: string
  toolId?: string
  toolInput?: unknown
  toolInputTruncated?: boolean
  mcpServer?: string
  family?: ToolFamily
  detail?: string
}
