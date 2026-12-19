<<<<<<< HEAD:app/panes/src/features/agent/api/agent-chat.ts
import type { ChatPhase } from '@/features/agent/api/chat/chat-phase'
import type { AgentTerminalWait } from '@/features/agent/api/prompt/agent-terminal-wait'
import type { PendingMove } from '@/features/agent/api/folder/pending-move'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
=======
import type { ChatPhase } from '@/features/agent/api/chat/chat-phase'
import type { AgentTerminalWait } from '@/features/agent/api/prompt/agent-terminal-wait'
import type { PendingMove } from '@/features/agent/api/folder/pending-move'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/api/chat/agent-chat.ts

export interface AgentChat {
  id: string
  workspaceId: string
  title: string
  liveRunnerId: string
  terminalSessionId: string
  surface?: LandingChatPresentation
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
