import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'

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
