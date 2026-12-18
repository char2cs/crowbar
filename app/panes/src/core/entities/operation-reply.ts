import type { Operation } from '@/core/entities/operation'
import type { OperationItem } from '@/core/entities/operation-item'

export type OperationReply = { operation: Operation } | { items: OperationItem[] }
