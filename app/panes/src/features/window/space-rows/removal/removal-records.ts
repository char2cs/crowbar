import type { EntityState } from '@/core/entities/entity/entity-state'
import type { Operation } from '@/core/entities/operation/operation'

export interface RemovalRecords {
  spaceId: string
  hostId: string
  folders: EntityState['byKind']['folder']
  threads: EntityState['byKind']['thread']
  operations: Readonly<Record<string, Operation>>
}
