<<<<<<< HEAD:app/panes/src/core/entities/sidebar/sidebar-views.ts
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { Project } from '@/lib/project/project'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
=======
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { Project } from '@/lib/project/project'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/core/entities/sidebar-views.ts

export interface SidebarViews {
  projects: Project[]
  workspaces: Record<string, WorkspaceDto>
  homeTrees: Record<string, HomeTree>
  chats: Record<string, AgentChat>
  byRunner: Record<string, string>
  synced: boolean
}
