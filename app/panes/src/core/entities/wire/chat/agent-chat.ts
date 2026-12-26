import type { ChatPhase } from '@/core/entities/wire/chat/chat-phase'
import type { AgentTerminalWait } from '@/core/entities/wire/chat/agent-terminal-wait'
import type { PendingMove } from '@/core/entities/wire/chat/pending-move'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'

export const UNTITLED_CHAT_LABEL = 'Untitled chat'

export interface AgentChat {
  id: string
  workspaceId: string
  title: string
  liveRunnerId: string
  terminalSessionId: string
  surface?: 'chat' | 'terminal'
  activeProviderId: string
  working: boolean
  createdAt: string
  version: number
  phase: ChatPhase
  parentId?: string
  order: number
  model?: string
  effort?: string
  launchModel?: string
  launchEffort?: string
  permissionLevel?: PermissionLevel
  terminalWait?: AgentTerminalWait
  pendingMove?: PendingMove
}
