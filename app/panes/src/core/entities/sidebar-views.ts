import type { AgentChat } from '@/features/agent/api/agent-chat-reads'
import type { Project } from '@/lib/project'
import type { WorkspaceDto } from '@/lib/dto/workspace-dto'
import type { HomeTree } from '@/core/entities/home-tree'

export interface SidebarViews {
  projects: Project[]
  workspaces: Record<string, WorkspaceDto>
  homeTrees: Record<string, HomeTree>
  chats: Record<string, AgentChat>
  byRunner: Record<string, string>
  synced: boolean
}
