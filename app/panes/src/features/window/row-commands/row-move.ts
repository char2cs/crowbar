import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { dropSlot } from '@/components/sidebar/drop/tree-drop-targets'
import { entityOf, entityStore, patchEntities } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey } from '@/core/stream/scope/host-scope'
import { setChatPlacement } from '@/features/agent/api/chat/agent-chat-commands'
import { patchFolder } from '@/features/window/row-commands/tree-calls'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import type { SpaceRows } from '@/features/window/space-rows/space-rows'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { report } from '@/lib/errors/report'

const FOLDER = 'folder'
const THREAD = 'thread'

type Slot = NonNullable<ReturnType<typeof dropSlot>>
type Facts = SpaceRows['facts']
type SpaceRef = Pick<HostedSpace, 'id' | 'hostId'>

interface Moved {
  facts: Facts
  movedId: string
  slot: Slot
  into: SidebarRow | undefined
}

interface Patches {
  folders: Record<string, Partial<Folder>>
  threads: Record<string, Partial<Thread>>
}

function threadParent(containerId: string | null, container: RowFacts | undefined) {
  if (!containerId) return { parentThreadId: undefined, folderId: undefined }
  if (container?.thread) return { parentThreadId: containerId, folderId: undefined }
  return { parentThreadId: undefined, folderId: containerId }
}

function folderTarget({ facts, slot: { parentId }, into }: Moved): string {
  if (!parentId) return ''
  if (into?.kind === 'chat') return parentId
  return facts.get(parentId)?.folder?.id ?? parentId
}

function folderParent(moved: Moved): Partial<Folder> {
  const { facts, slot, into } = moved
  if (slot.parentId === slot.from) return {}
  if (into?.kind !== 'chat') return { parentId: folderTarget(moved), parentThreadId: undefined }
  const worktree = facts.get(into.id)?.folder?.id
  return { parentThreadId: into.id, ...(worktree && { parentId: worktree }) }
}

function patchRow(
  patches: Patches,
  hostId: string,
  moved: Moved,
  [id, order]: [string, number],
): void {
  const { facts, movedId, slot } = moved
  const held = facts.get(id)
  const folderId = held?.folder?.id ?? entityOf(entityStore.getState(), FOLDER, hostId, id)?.id
  const isMoved = id === movedId
  if (folderId) {
    const under = isMoved && folderParent(moved)
    patches.folders[entityKey(hostId, folderId)] = { order, ...under }
    return
  }
  const container = slot.parentId ? facts.get(slot.parentId) : undefined
  const under = isMoved && threadParent(slot.parentId, container)
  patches.threads[entityKey(hostId, id)] = { order, ...under }
}

function holderOf(hostId: string, id: string, held: RowFacts | undefined): string {
  const s = entityStore.getState()
  const thread = entityOf(s, THREAD, hostId, id)
  const above = held?.folder ? held.folder.parentThreadId : thread?.parentThreadId
  const underThread = above && entityOf(s, THREAD, hostId, above)
  const filedIn = held?.folder ? held.folder.parentId : thread?.folderId
  let parent = underThread ? undefined : filedIn
  let holder = id
  while (parent) {
    const folder = entityOf(s, FOLDER, hostId, parent)
    if (!folder?.detached) break
    holder = folder.id
    parent = folder.parentId
  }
  return holder
}

function shownAtOnce({ hostId }: SpaceRef, moved: Moved): () => void {
  const patches: Patches = { folders: {}, threads: {} }
  const held = moved.slot.siblings.map((id) =>
    id === moved.movedId ? id : holderOf(hostId, id, moved.facts.get(id)),
  )
  ;[...new Set(held)].forEach((id, order) => patchRow(patches, hostId, moved, [id, order]))
  const undo = [patchEntities(FOLDER, patches.folders), patchEntities(THREAD, patches.threads)]
  return () => undo.forEach((restore) => restore())
}

const stays = () => {}

function waitsForTurn(rows: SpaceRows['rows'], { facts, movedId }: Moved): boolean {
  return !facts.get(movedId)?.folder && rows.some((row) => row.id === movedId && row.working)
}

function send(space: SpaceRef, moved: Moved): Promise<unknown> {
  const { facts, movedId, slot } = moved
  const { parentId, from, index } = slot
  const folder = facts.get(movedId)?.folder
  if (!folder) {
    const move = { parentId: parentId ?? '', index, requestId: crypto.randomUUID() }
    return setChatPlacement(space.id, movedId, move)
  }
  const change = { order: index, ...(parentId !== from && { parentId: folderTarget(moved) }) }
  return patchFolder(space, folder.id, change)
}

export async function moveRow(
  space: SpaceRef,
  { rows, facts }: SpaceRows,
  drop: Parameters<typeof dropSlot>[1],
): Promise<void> {
  const settled = rows.filter((row) => facts.get(row.id)?.ready)
  const slot = dropSlot(settled, drop)
  if (!slot) return
  const into = settled.find((row) => row.id === slot.parentId)
  const moved = { facts, movedId: drop.subjectId, slot, into }
  const undo = waitsForTurn(rows, moved) ? stays : shownAtOnce(space, moved)
  try {
    await send(space, moved)
  } catch (err) {
    undo()
    report(err, { action: 'Move' })
  }
}
