import type { PermissionLevel } from '@/features/agent/api/agent-providers-api'

export interface PermissionTarget {
  wsId: string
  chatId: string
  levels?: PermissionLevel[]
  draft?: { hostId: string; level: PermissionLevel | ''; onPick: (level: PermissionLevel) => void }
}
