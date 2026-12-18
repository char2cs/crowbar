import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'

export interface AgentProvider {
  id: string
  displayName: string
  icon: string
  connected: boolean
  enabled: boolean
  mcpEnabled: boolean
  modelSelect: boolean
  effortSelect: boolean
  activityEvents?: string[]
  compaction: boolean
  shellStop?: boolean
  hasTerminal: boolean
  hotswap: boolean
  promptAcceptsDuring?: PromptMoment[]
  terminalStartHere: boolean
  signIn?: string
  models?: string[]
  defaultModel?: string
  efforts?: Record<string, string[]>
  defaultEfforts?: Record<string, string>
  permissionLevels?: PermissionLevel[]
}
