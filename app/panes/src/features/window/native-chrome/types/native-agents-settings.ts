import type { AgentProvider } from '@/features/agent/api/agent-provider'
import type { PermissionLevel } from '@/features/agent/api/permission-level'
import type { AgentProvidersStatus } from '@/features/settings/stores/agent-providers-store'

export type NativeAgentsSettings = {
  hostId: string
  hostName: string
  status: AgentProvidersStatus
  providers: AgentProvider[]
  permissionLevel: PermissionLevel
}
