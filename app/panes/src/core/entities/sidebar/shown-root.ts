import type { EntityState } from '@/core/entities/entity/entity-state'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'

export interface ShownRoot {
  path: string
  readOnlyReason: string | null
}

const USER_OWNER = 'user'

interface HostTree {
  s: EntityState
  hostId: string
  keyed: Map<string, Folder>
}

function folderOf({ s, hostId }: HostTree, id: string | undefined): Folder | undefined {
  return id ? s.byKind.folder[entityKey(hostId, id)]?.data : undefined
}

function threadOf({ s, hostId }: HostTree, id: string | undefined): Thread | undefined {
  return id ? s.byKind.thread[entityKey(hostId, id)]?.data : undefined
}

function upward<T>(first: T | undefined, above: (from: T) => T | undefined): T[] {
  const chain = new Set<T>()
  let at = first
  while (at && !chain.has(at)) {
    chain.add(at)
    at = above(at)
  }
  return [...chain]
}

function foldersFrom(tree: HostTree, id: string | undefined): Folder[] {
  return upward(folderOf(tree, id), (folder) => folderOf(tree, folder.parentId))
}

function branchFolder(tree: HostTree, thread: Thread): Folder | undefined {
  for (const at of upward(thread, (from) => threadOf(tree, from.parentThreadId))) {
    const keyed = tree.keyed.get(entityKey(tree.hostId, at.thread))
    if (keyed?.path) return keyed
    const above = foldersFrom(tree, at.folderId).find((folder) => folder.path)
    if (above) return above
  }
  return undefined
}

function lockReason(tree: HostTree, thread: Thread): string | null {
  const branch = branchFolder(tree, thread)
  const owned = foldersFrom(tree, branch?.id).find(
    (folder) => folder.owner && folder.owner !== USER_OWNER,
  )
  return owned?.writeDeny.denied ? (owned.writeDeny.reason ?? '') : null
}

function threadRoot(tree: HostTree, thread: Thread): ShownRoot {
  const path = foldersFrom(tree, thread.folderId).find((folder) => folder.path)?.path
  const space = tree.s.byKind.space[entityKey(tree.hostId, thread.spaceId)]?.data
  return { path: path ?? space?.root ?? '', readOnlyReason: lockReason(tree, thread) }
}

function keyedFolders(s: EntityState): Map<string, Folder> {
  const made = Object.entries(s.byKind.folder).flatMap(([key, { data }]) => {
    if (!data.forThread || data.detached) return []
    return [[entityKey(splitHostKey(key).hostId, data.forThread), data] as const]
  })
  return new Map(made)
}

export function shownRoots(s: EntityState): Record<string, ShownRoot> {
  const keyed = keyedFolders(s)
  const spaces = Object.entries(s.byKind.space).map(([key, { data }]) => {
    return [splitHostKey(key).id, { path: data.root, readOnlyReason: null }] as const
  })
  const threads = Object.entries(s.byKind.thread).map(([key, { data }]) => {
    const { hostId, id } = splitHostKey(key)
    return [id, threadRoot({ s, hostId, keyed }, data)] as const
  })
  return Object.fromEntries([...spaces, ...threads])
}
