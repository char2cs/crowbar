import type { AgentProvider, PermissionLevel } from '@/features/agent/api/agent-providers-api'
import type { AgentProvidersStatus } from '@/features/settings/stores/types/agent-providers-status'

export type NativeAgentsSettings = {
  hostId: string
  hostName: string
  status: AgentProvidersStatus
  providers: AgentProvider[]
  permissionLevel: PermissionLevel
}
