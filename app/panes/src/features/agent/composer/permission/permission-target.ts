import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'

interface PermissionDraft {
  hostId: string
  level: PermissionLevel | ''
  onPick(level: PermissionLevel): void
}

export interface PermissionTarget {
  wsId: string
  chatId: string
  levels?: PermissionLevel[]
  draft?: PermissionDraft
}
