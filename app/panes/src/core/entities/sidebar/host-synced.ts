import type { EntityState } from '@/core/entities/entity/entity-state'
import { hostScope, splitHostKey } from '@/core/stream/scope/host-scope'

export function isHostSynced(s: EntityState, hostId: string): boolean {
  if (!s.loaded[hostScope(hostId, 'spaces')]) return false
  return Object.keys(s.byKind.space).every((key) => {
    const space = splitHostKey(key)
    return space.hostId !== hostId || !!s.loaded[hostScope(hostId, `space:${space.id}`)]
  })
}
