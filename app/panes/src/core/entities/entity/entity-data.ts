import type { Operation } from '@/core/entities/operation/operation'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import type { LiveChat } from '@/core/entities/wire/chat'
import type { Space } from '@/core/entities/wire/space'
import type { Presence } from '@/core/entities/wire/presence'
import type { ThreadDto } from '@/lib/dto/thread/thread-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'

export interface EntityData {
  operation: Operation
  review_thread: ThreadDto
  space: Space
  repo: RepoDto
  workspace: WorkspaceDto
  chat: LiveChat
  thread: Thread
  folder: Folder
  telemetry: AgentTelemetry
  presence: Presence
}
