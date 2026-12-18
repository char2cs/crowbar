import type { EntityData } from '@/core/entities/entity/entity-data'
import type { StoredKind } from '@/core/entities/entity/stored-kind'
import type { Versioned } from '@/core/entities/entity/versioned'

export interface EntityState {
  epochs: Record<string, string>
  byKind: { [K in StoredKind]: Record<string, Versioned<EntityData[K]>> }
  members: Record<string, Record<string, true>>
  fresh: Record<string, Record<string, true>>
  synced: Record<string, true>
  loaded: Record<string, true>
  unread: Record<string, readonly string[]>
}
