import type { Operation } from '@/core/entities/operation/operation'
import type { OperationItem } from '@/core/entities/operation/operation-item'

export type OperationReply = { operation: Operation } | { items: OperationItem[] }
