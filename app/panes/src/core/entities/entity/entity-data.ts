import type { Operation } from '@/core/entities/operation/operation'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import type { LiveChat } from '@/core/entities/wire/live-chat'
import type { Space } from '@/core/entities/wire/space'
import type { Presence } from '@/core/entities/wire/presence'
import type { TelemetryRecord } from '@/core/entities/entity/telemetry-record'

export interface EntityData {
  operation: Operation
  space: Space
  chat: LiveChat
  thread: Thread
  folder: Folder
  telemetry: TelemetryRecord
  presence: Presence
}
