import type { OperationItem } from '@/core/entities/operation/operation-item'
import type { OperationState } from '@/core/entities/operation/operation-state'
import type { Problem } from '@/lib/errors/problem/problem'

export interface Operation {
  id: string
  kind: string
  label: string
  spaceId: string
  folderId?: string
  threadId?: string
  parentThreadId?: string
  state: OperationState
  items: OperationItem[]
  error?: Problem
  leaseUntil?: string
  dismissed: boolean
  version?: number
  originKind?: string
  originName?: string
  actionId?: string
  attempt?: number
  createdAt: string
  updatedAt: string
  local?: true
  snapshot?: boolean
}
