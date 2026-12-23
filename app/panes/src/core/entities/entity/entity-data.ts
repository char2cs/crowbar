import type { Operation } from '@/core/entities/operation/operation'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import type { LiveChat } from '@/core/entities/wire/live-chat'
import type { Space } from '@/core/entities/wire/space'
import type { Presence } from '@/core/entities/wire/presence'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'

export interface EntityData {
  operation: Operation
  space: Space
  chat: LiveChat
  thread: Thread
  folder: Folder
  telemetry: AgentTelemetry
  presence: Presence
}
