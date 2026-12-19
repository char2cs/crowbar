import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { Project } from '@/lib/project/project'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'

export interface SidebarViews {
  projects: Project[]
  workspaces: Record<string, WorkspaceDto>
  homeTrees: Record<string, HomeTree>
  chats: Record<string, AgentChat>
  byRunner: Record<string, string>
  synced: boolean
}
