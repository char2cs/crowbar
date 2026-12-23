import { startThread } from '@/components/layout/action/thread-create'
import { performRenameChat } from '@/components/sidebar/row/row-actions'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { applyEntityFrame, patchEntities } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import { entityKey } from '@/core/stream/scope/host-scope'
import { nativePrompt } from '@/features/window/native-chrome/native-chrome-bridge'
import {
  deleteFolder,
  deleteThread,
  patchFolder,
  postCancelMove,
  postFolder,
  type SpaceRef,
} from '@/features/window/row-commands/tree-calls'
import type { RowFacts } from '@/features/window/space-rows/space-rows'
import { report } from '@/lib/errors/report'
import { holdRowRemoval } from '@/lib/store/local-operations'

const NEW_FOLDER = 'New folder'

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
  if (row.kind === 'chat') return performRenameChat(row.id, name)
  if (facts.folder) return renameFolder(space, facts.folder, name)
}

function newFolderRecord(space: SpaceRef, id: string, parentId: string): Folder {
  return {
    id,
    spaceId: space.spaceId,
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
  const holds = row.kind === 'folder' || facts.owner !== null
  const parentId = (holds && facts.folder?.id) || ''
  const id = crypto.randomUUID()
  const frame = { t: 'entity', scope: `space:${space.spaceId}`, kind: 'folder', id } as const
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
    projectId: space.spaceId,
    workspaceId: space.spaceId,
    folderId: facts.thread?.folderId || facts.folder?.id,
    parentThreadId: row.kind === 'chat' ? row.id : undefined,
    onCreated,
  })
}

export async function removeRow(space: SpaceRef, row: SidebarRow, facts: RowFacts): Promise<void> {
  const isFolder = row.kind === 'folder'
  const folderId = isFolder ? facts.folder?.id : undefined
  const removal = holdRowRemoval({
    kind: isFolder ? 'folder.remove' : 'thread.remove',
    spaceId: space.spaceId,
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
  const undo = patchEntities('chat', { [key]: { pendingMove: undefined } })
  try {
    await postCancelMove(space, threadId)
  } catch (err) {
    undo()
    report(err, { action: 'Cancel move' })
  }
}
