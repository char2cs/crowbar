import { dropSlot, type Drop } from '@/components/sidebar/drop/tree-drop-targets'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { patchEntities } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey } from '@/core/stream/scope/host-scope'
import { setChatPlacement } from '@/features/agent/api/chat/agent-chat-commands'
import { patchFolder, type SpaceRef } from '@/features/window/row-commands/tree-calls'
import type { RowFacts, SpaceRows } from '@/features/window/space-rows/space-rows'
import { report } from '@/lib/errors/report'

type Slot = NonNullable<ReturnType<typeof dropSlot>>

function threadParent(containerId: string | null, container: RowFacts | undefined) {
  if (!containerId) return { parentThreadId: undefined, folderId: undefined }
  if (container?.thread) return { parentThreadId: containerId, folderId: undefined }
  return { parentThreadId: undefined, folderId: containerId }
}

function shownAtOnce(
  { hostId }: SpaceRef,
  facts: SpaceRows['facts'],
  movedId: string,
  { siblings, parentId }: Slot,
): () => void {
  const container = parentId ? facts.get(parentId) : undefined
  const folders: Record<string, Partial<Folder>> = {}
  const threads: Record<string, Partial<Thread>> = {}
  siblings.forEach((id, order) => {
    const held = facts.get(id)
    const moved = id === movedId
    if (held?.folder) {
      const under = { parentId: container?.folder?.id ?? parentId ?? '' }
      folders[entityKey(hostId, held.folder.id)] = { order, ...(moved && under) }
    } else {
      const under = threadParent(parentId, container)
      threads[entityKey(hostId, id)] = { order, ...(moved && under) }
    }
  })
  const undo = [patchEntities('folder', folders), patchEntities('thread', threads)]
  return () => undo.forEach((restore) => restore())
}

function send(
  space: SpaceRef,
  facts: SpaceRows['facts'],
  movedId: string,
  { parentId, from, index }: Slot,
): Promise<unknown> {
  const folder = facts.get(movedId)?.folder
  if (!folder) {
    const move = { parentId: parentId ?? '', index, requestId: crypto.randomUUID() }
    return setChatPlacement(space.spaceId, movedId, move)
  }
  const container = parentId ? (facts.get(parentId)?.folder?.id ?? parentId) : ''
  const change = { order: index, ...(parentId !== from && { parentId: container }) }
  return patchFolder(space, folder.id, change)
}

export async function moveRow(
  space: SpaceRef,
  rows: readonly SidebarRow[],
  facts: SpaceRows['facts'],
  drop: Drop,
): Promise<void> {
  const settled = rows.filter((row) => facts.get(row.id)?.ready)
  const slot = dropSlot(settled, drop)
  if (!slot) return
  const undo = shownAtOnce(space, facts, drop.subjectId, slot)
  try {
    await send(space, facts, drop.subjectId, slot)
  } catch (err) {
    undo()
    report(err, { action: 'Move' })
  }
}
