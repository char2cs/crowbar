import type { Operation } from '@/core/entities/operation'

export interface OperationsState {
  ops: Record<string, Operation>
  hostOf: Record<string, string>
  latestFor: Record<string, string>
}
