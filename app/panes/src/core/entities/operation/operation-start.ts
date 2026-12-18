import type { EntityRef } from '@/core/entities/entity/entity-ref'
import type { OperationItem } from '@/core/entities/operation/operation-item'

export interface OperationStart {
  kind: string
  subject: EntityRef
  projectId: string
  label: string
  items?: OperationItem[]
}
