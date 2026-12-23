import { entityStore, forgetScope, type EntityState } from '@/core/entities/entity/entity-store'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { holdScope } from '@/core/stream/stream'

function follow(spaces: EntityState['byKind']['space'], held: Map<string, () => void>) {
  for (const [key, release] of held) {
    if (key in spaces) continue
    held.delete(key)
    release()
    const { hostId, id } = splitHostKey(key)
    forgetScope(hostId, `space:${id}`)
  }
  for (const key of Object.keys(spaces)) {
    if (held.has(key)) continue
    const { hostId, id } = splitHostKey(key)
    held.set(key, holdScope(hostId, `space:${id}`))
  }
}

export function followSpaces(): () => void {
  const held = new Map<string, () => void>()
  follow(entityStore.getState().byKind.space, held)
  const stop = entityStore.subscribe((s, prev) => {
    if (s.byKind.space !== prev.byKind.space) follow(s.byKind.space, held)
  })
  return () => {
    stop()
    for (const release of held.values()) release()
    held.clear()
  }
}
