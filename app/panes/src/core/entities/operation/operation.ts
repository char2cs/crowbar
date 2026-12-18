import type { EntityRef } from '@/core/entities/entity/entity-ref'
import type { OperationItem } from '@/core/entities/operation/operation-item'
import type { OperationState } from '@/core/entities/operation/operation-state'
import type { Problem } from '@/lib/errors/problem/problem'

export interface Operation {
  id: string
  kind: string
  subject: EntityRef
  projectId: string
  label: string
  state: OperationState
  items: OperationItem[]
  error?: Problem
  dismissed: boolean
  version: number
  createdAt: string
  updatedAt: string
  local?: true
  snapshot?: boolean
}
