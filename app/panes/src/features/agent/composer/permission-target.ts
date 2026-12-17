import type { PermissionLevel } from '@/features/agent/api/agent-providers-api'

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
