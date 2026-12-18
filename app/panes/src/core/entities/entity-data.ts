import type { Operation } from '@/core/entities/operation'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { FolderDto } from '@/lib/dto/folder-dto'
import type { Project } from '@/lib/project'
import type { ThreadDto } from '@/lib/dto/thread-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace-dto'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import type { ChatEntity } from '@/core/entities/chat-entity'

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
