import type { ItemBase } from '@/features/agent/stores/item/item-base'
import type { ShellStatus } from '@/features/agent/stores/item/status/shell-status'

export interface ShellItem extends ItemBase {
  kind: 'shell'
  shellId: string
  shellKind: 'shell' | 'monitor'
  command: string
  label: string
  cwd?: string
  ref?: string
  persistent?: boolean
  timeoutMs?: number
  status: ShellStatus
  stopping?: boolean
  exitCode?: number
  tail?: string
  summary?: string
  startedAt: string
  endedAt?: string
}
