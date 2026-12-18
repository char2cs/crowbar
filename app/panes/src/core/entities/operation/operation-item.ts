import type { EntityRef } from '@/core/entities/entity/entity-ref'
import type { OperationState } from '@/core/entities/operation/operation-state'
import type { Problem } from '@/lib/errors/problem/problem'

export interface OperationItem {
  ref: EntityRef
  label: string
  state: OperationState
  error?: Problem
  parentId?: string
}
