import type { EntityState } from '@/core/entities/entity/entity-state'
import type { Folder } from '@/core/entities/wire/folder'
import { entityKey } from '@/core/stream/scope/host-scope'

export function threadFolderId(
  s: EntityState,
  hostId: string,
  threadId: string,
): string | undefined {
  const folderOf = (id: string): Folder | undefined => s.byKind.folder[entityKey(hostId, id)]?.data
  const seen = new Set<string>()
  let id = s.byKind.thread[entityKey(hostId, threadId)]?.data.folderId
  while (id && !seen.has(id)) {
    seen.add(id)
    const folder = folderOf(id)
    if (folder?.path) return id
    id = folder?.parentId
  }
  return undefined
}
