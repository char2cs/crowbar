import type { Operation } from '@/core/entities/operation/operation'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { FolderDto } from '@/lib/dto/folder-dto'
import type { Space } from '@/core/entities/wire/space'
import type { Presence } from '@/core/entities/wire/presence'
import type { ThreadDto } from '@/lib/dto/thread/thread-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import type { ChatEntity } from '@/core/entities/chat/chat-entity'

export interface EntityData {
  operation: Operation
  review_thread: ThreadDto
  space: Space
  repo: RepoDto
  workspace: WorkspaceDto
  chat: ChatEntity
  folder: FolderDto
  telemetry: AgentTelemetry
  presence: Presence
}
