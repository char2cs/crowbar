import type { ItemBase } from '@/features/agent/stores/item/item-base'
import type { SubagentStatus } from '@/features/agent/stores/item/status/subagent-status'

export interface SubagentItem extends ItemBase {
  kind: 'subagent'
  spawnToolId?: string
  scope?: string
  title: string
  type: string
  status: SubagentStatus
  result?: string
  usage?: { tokens?: number; toolUses?: number; durationMs?: number }
  fullSeq?: number
  parentWaiting: boolean
  startedAt: string
  endedAt?: string
}
