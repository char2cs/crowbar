import { startThread } from '@/components/layout/action/thread-create'
import { performRenameChat } from '@/components/sidebar/row/row-actions'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { applyEntityFrame, patchEntities } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import { entityKey } from '@/core/stream/scope/host-scope'
import { nativePrompt } from '@/features/window/native-chrome/native-chrome-bridge'
import { deleteFolder, patchFolder, postFolder } from '@/features/window/row-commands/tree-calls'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { cancelThreadMove, deleteThread } from '@/lib/api/thread/thread-calls'
import { report } from '@/lib/errors/report'
import { holdRowRemoval } from '@/lib/store/local-operations'

type SpaceRef = Pick<HostedSpace, 'id' | 'hostId'>

const NEW_FOLDER = 'New folder'
const FOLDER = 'folder'
const CHAT = 'chat'

async function renameFolder(space: SpaceRef, folder: Folder, name: string): Promise<void> {
  const key = entityKey(space.hostId, folder.id)
  const undo = patchEntities('folder', { [key]: { style: { ...folder.style, label: name } } })
  try {
    await patchFolder(space, folder.id, { name })
  } catch (err) {
    undo()
    report(err, { action: 'Failed to rename folder' })
  }
}

export async function renameRow(space: SpaceRef, row: SidebarRow, facts: RowFacts): Promise<void> {
  const answer = await nativePrompt({
    title: 'Rename',
    message: null,
    value: row.label,
    placeholder: row.label,
    confirmLabel: 'Rename',
  })
  const name = answer?.trim()
  if (!name || name === row.label) return
  if (row.kind === CHAT) return performRenameChat(row.id, name)
  if (facts.folder) return renameFolder(space, facts.folder, name)
}

function newFolderRecord(space: SpaceRef, id: string, parentId: string): Folder {
  return {
    id,
    spaceId: space.id,
    parentId,
    order: Number.MAX_SAFE_INTEGER,
    owner: 'user',
    style: { label: NEW_FOLDER },
    state: { kind: 'ready' },
    rev: 0,
    enabled: true,
    writeDeny: { denied: false },
  }
}

export async function createFolder(
  space: SpaceRef,
  row: SidebarRow,
  facts: RowFacts,
): Promise<void> {
  const holds = row.kind === FOLDER || facts.owner !== null
  const parentId = (holds && facts.folder?.id) || ''
  const id = crypto.randomUUID()
  const frame = { t: 'entity', scope: `space:${space.id}`, kind: FOLDER, id } as const
  applyEntityFrame(space.hostId, { ...frame, v: 0, data: newFolderRecord(space, id, parentId) })
  try {
    await postFolder(space, { id, name: NEW_FOLDER, parentId })
  } catch (err) {
    applyEntityFrame(space.hostId, { ...frame, gone: true })
    report(err, { action: 'Failed to create folder' })
  }
}

export function newThread(
  space: SpaceRef,
  row: SidebarRow,
  facts: RowFacts,
  onCreated: (chatId: string) => Promise<void>,
): Promise<void> {
  return startThread({
    inFlightKey: `thread:${row.id}`,
    projectId: space.id,
    workspaceId: space.id,
    folderId: facts.thread?.folderId || facts.folder?.id,
    parentThreadId: row.kind === CHAT ? row.id : undefined,
    onCreated,
  })
}

export async function removeRow(space: SpaceRef, row: SidebarRow, facts: RowFacts): Promise<void> {
  const isFolder = row.kind === FOLDER
  const folderId = isFolder ? facts.folder?.id : undefined
  const removal = holdRowRemoval({
    kind: isFolder ? 'folder.remove' : 'thread.remove',
    spaceId: space.id,
    folderId,
    threadId: row.id === folderId ? undefined : row.id,
  })
  try {
    await (folderId ? deleteFolder(space, folderId) : deleteThread(space, row.id))
    removal.settle()
  } catch (err) {
    removal.restore()
    report(err, { action: `Couldn’t remove ${row.label}` })
  }
}

export async function cancelMove(space: SpaceRef, threadId: string): Promise<void> {
  const key = entityKey(space.hostId, threadId)
  const undo = [
    patchEntities('thread', { [key]: { pendingMove: undefined } }),
    patchEntities('chat', { [key]: { pendingMove: undefined } }),
  ]
  try {
    await cancelThreadMove(space, threadId)
  } catch (err) {
    undo.forEach((restore) => restore())
    report(err, { action: 'Cancel move' })
  }
}
