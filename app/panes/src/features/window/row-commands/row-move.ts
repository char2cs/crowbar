import { dropSlot } from '@/components/sidebar/drop/tree-drop-targets'
import { patchEntities } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey } from '@/core/stream/scope/host-scope'
import { setChatPlacement } from '@/features/agent/api/chat/agent-chat-commands'
import { patchFolder } from '@/features/window/row-commands/tree-calls'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import type { SpaceRows } from '@/features/window/space-rows/space-rows'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { report } from '@/lib/errors/report'

type Slot = NonNullable<ReturnType<typeof dropSlot>>
type Facts = SpaceRows['facts']
type SpaceRef = Pick<HostedSpace, 'id' | 'hostId'>

interface Moved {
  facts: Facts
  movedId: string
  slot: Slot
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

function patchRow(
  patches: Patches,
  hostId: string,
  { facts, movedId, slot: { parentId } }: Moved,
  [id, order]: [string, number],
): void {
  const held = facts.get(id)
  const moved = id === movedId
  const container = parentId ? facts.get(parentId) : undefined
  if (held?.folder) {
    const under = { parentId: container?.folder?.id ?? parentId ?? '' }
    patches.folders[entityKey(hostId, held.folder.id)] = { order, ...(moved && under) }
    return
  }
  const under = threadParent(parentId, container)
  patches.threads[entityKey(hostId, id)] = { order, ...(moved && under) }
}

function shownAtOnce({ hostId }: SpaceRef, moved: Moved): () => void {
  const patches: Patches = { folders: {}, threads: {} }
  moved.slot.siblings.forEach((id, order) => patchRow(patches, hostId, moved, [id, order]))
  const undo = [patchEntities('folder', patches.folders), patchEntities('thread', patches.threads)]
  return () => undo.forEach((restore) => restore())
}

const stays = () => {}

function waitsForTurn(rows: SpaceRows['rows'], { facts, movedId }: Moved): boolean {
  return !facts.get(movedId)?.folder && rows.some((row) => row.id === movedId && row.working)
}

function send(space: SpaceRef, { facts, movedId, slot }: Moved): Promise<unknown> {
  const { parentId, from, index } = slot
  const folder = facts.get(movedId)?.folder
  if (!folder) {
    const move = { parentId: parentId ?? '', index, requestId: crypto.randomUUID() }
    return setChatPlacement(space.id, movedId, move)
  }
  const container = parentId ? (facts.get(parentId)?.folder?.id ?? parentId) : ''
  const change = { order: index, ...(parentId !== from && { parentId: container }) }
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
  const moved = { facts, movedId: drop.subjectId, slot }
  const undo = waitsForTurn(rows, moved) ? stays : shownAtOnce(space, moved)
  try {
    await send(space, moved)
  } catch (err) {
    undo()
    report(err, { action: 'Move' })
  }
}
