import type { OperationState } from '@/core/entities/operation/operation-state'
import type { Problem } from '@/lib/errors/problem/problem'

export interface OperationItem {
  id: string
  label: string
  state: OperationState
  error?: Problem
}
