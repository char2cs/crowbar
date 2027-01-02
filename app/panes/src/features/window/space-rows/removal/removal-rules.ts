import type { Operation } from '@/core/entities/operation/operation'
import type { Folder } from '@/core/entities/wire/folder'
import { entityKey } from '@/core/stream/scope/host-scope'
import type { RemovalRecords } from '@/features/window/space-rows/removal/removal-records'
import type { Takes } from '@/features/window/space-rows/removal/takes'

export const takesHungThreads: Takes = ({ folder, thread }, parentId) =>
  !folder && (!thread || thread.parentThreadId === parentId)

const takesNothing: Takes = () => false

export function folderOf({ hostId, folders }: RemovalRecords, id: string | undefined) {
  return id ? folders[entityKey(hostId, id)]?.data : undefined
}

function isFiledIn(records: RemovalRecords, folder: Folder, holderId: string): boolean {
  const seen = new Set<string>()
  for (let at: Folder | undefined = folder; at; at = folderOf(records, at.parentId)) {
    if (at.id === holderId) return true
    if (seen.has(at.id)) return false
    seen.add(at.id)
  }
  return false
}

type Rule = (records: RemovalRecords, op: Operation) => Takes

const RULES: Readonly<Partial<Record<string, Rule>>> = {
  'thread.remove': () => takesHungThreads,
  'folder.remove': () => takesNothing,
  'row.hold':
    (records, { folderId }) =>
    ({ folder }) =>
      !folder || !folderId || isFiledIn(records, folder, folderId),
}

function stillStored(
  { hostId, folders, threads }: RemovalRecords,
  { folderId, threadId }: Operation,
) {
  if (folderId) return Boolean(folders[entityKey(hostId, folderId)])
  return Boolean(threadId && threads[entityKey(hostId, threadId)])
}

export function removalsOf(records: RemovalRecords): ReadonlyMap<string, Takes> {
  const held = Object.values(records.operations).filter(
    (op) => op.spaceId === records.spaceId && stillStored(records, op),
  )
  return new Map(
    held.flatMap((op) => {
      const takes = RULES[op.kind]?.(records, op)
      const rowId = op.threadId ?? op.folderId
      return takes && rowId ? [[rowId, takes] as const] : []
    }),
  )
}
