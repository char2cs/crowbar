import type { EntityState } from '@/core/entities/entity/entity-state'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'

export interface ShownRoot {
  path: string
  readOnly: boolean
}

function threadRoot(s: EntityState, hostId: string, thread: Thread): ShownRoot {
  let path = ''
  let readOnly = false
  const seen = new Set<string>()
  let id = thread.folderId
  while (id && !seen.has(id)) {
    seen.add(id)
    const folder: Folder | undefined = s.byKind.folder[entityKey(hostId, id)]?.data
    path ||= folder?.path ?? ''
    readOnly ||= folder?.writeDeny.denied === true
    id = folder?.parentId
  }
  const space = s.byKind.space[entityKey(hostId, thread.spaceId)]?.data
  return { path: path || (space?.root ?? ''), readOnly }
}

export function shownRoots(s: EntityState): Record<string, ShownRoot> {
  const spaces = Object.entries(s.byKind.space).map(([key, { data }]) => {
    return [splitHostKey(key).id, { path: data.root, readOnly: false }] as const
  })
  const threads = Object.entries(s.byKind.thread).map(([key, { data }]) => {
    const { hostId, id } = splitHostKey(key)
    return [id, threadRoot(s, hostId, data)] as const
  })
  return Object.fromEntries([...spaces, ...threads])
}
