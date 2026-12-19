import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { AgentProvidersStatus } from '@/features/settings/stores/types/agent-providers-status'

export type NativeAgentsSettings = {
  hostId: string
  hostName: string
  status: AgentProvidersStatus
  providers: AgentProvider[]
  permissionLevel: PermissionLevel
}
