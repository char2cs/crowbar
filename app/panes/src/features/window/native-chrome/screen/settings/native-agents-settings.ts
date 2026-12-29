import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import type { DescriptorReport } from '@/features/agent/api/provider/descriptor-report'
import type { AgentProvidersStatus } from '@/features/settings/types/agent-providers-status'

export type NativeAgentsSettings = {
  hostId: string
  hostName: string
  status: AgentProvidersStatus
  providers: AgentProvider[]
  permissionLevel: PermissionLevel
  blockedDescriptors: DescriptorReport[]
  refusal: string | null
}
