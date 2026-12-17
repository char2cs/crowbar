import type { EntityRef } from '@/core/entities/entity-ref'
import type { OperationState } from '@/core/entities/operation-state'
import type { Problem } from '@/lib/errors/problem'

export interface OperationItem {
  ref: EntityRef
  label: string
  state: OperationState
  error?: Problem
  parentId?: string
}
