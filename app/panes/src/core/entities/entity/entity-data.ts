import type { Operation } from '@/core/entities/operation/operation'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { FolderDto } from '@/lib/dto/folder-dto'
<<<<<<< HEAD:app/panes/src/core/entities/entity/entity-data.ts
import type { Project } from '@/lib/project/project'
import type { ThreadDto } from '@/lib/dto/thread/thread-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import type { ChatEntity } from '@/core/entities/chat/chat-entity'
=======
import type { Project } from '@/lib/project/project'
import type { ThreadDto } from '@/lib/dto/thread/thread-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import type { ChatEntity } from '@/core/entities/chat/chat-entity'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/core/entities/entity-data.ts

interface PresenceDto {
  viewers: number
}

export interface EntityData {
  operation: Operation
  review_thread: ThreadDto
  project: Project
  repo: RepoDto
  workspace: WorkspaceDto
  chat: ChatEntity
  folder: FolderDto
  telemetry: AgentTelemetry
  presence: PresenceDto
}
