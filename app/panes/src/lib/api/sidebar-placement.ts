import { OwningChatNotRecordedError } from '@/lib/owning-chat-not-recorded-error'
import { apiFetch } from '@/lib/api/fetch'
import { folderDTOFromWire, partitionShifted, type ChatsFolderWireDTO } from '@/lib/api/wire'
import { getHomeTree } from '@/core/entities/home-rows'
import { projectBase, repoBase } from '@/lib/project-url'
import { getOwningChatId, getWorkspaceScope } from '@/lib/workspace-scope'
import { isHomeWorkspace, threadsBaseForWorkspace, workspaceBase } from '@/lib/workspace-scope-url'
import type { FolderDTO } from '@/lib/types'

const JSON_HEADERS = { 'Content-Type': 'application/json' }
const PATCH = 'PATCH'

interface WorkspacePlacement {
  folderId?: string
  order?: number
}

interface PlacedRow {
  id: string
  parentId: string
  order: number
}

interface WorkspaceWriteResult {
  workspace: PlacedRow
  shifted: PlacedRow[]
}

function toPlacedRow(raw: { id: string; parentId?: string; order?: number }): PlacedRow {
  return { id: raw.id, parentId: raw.parentId ?? '', order: raw.order ?? 0 }
}

interface RawPlacedRow {
  id: string
  parentId?: string
  order?: number
}

function placementBody(placement: WorkspacePlacement): string {
  return JSON.stringify({
    ...(placement.folderId !== undefined && { parentId: placement.folderId }),
    ...(placement.order !== undefined && { order: placement.order }),
  })
}

async function placeHomeWorkspace(
  wsId: string,
  placement: WorkspacePlacement,
): Promise<WorkspaceWriteResult> {
  const projectId = getWorkspaceScope(wsId)?.projectId ?? ''
  const chatId = getOwningChatId(wsId)
  const held = getHomeTree(projectId)
  const chat = held.chats.find((c) => c.id === chatId)
  if (!chatId || !chat) throw new OwningChatNotRecordedError(wsId)
  const parentId = placement.folderId ?? chat.parentId ?? ''
  const order = placement.order ?? chat.order
  await apiFetch(`${threadsBaseForWorkspace(wsId)}/${encodeURIComponent(chatId)}/placement`, {
    method: PATCH,
    headers: JSON_HEADERS,
    body: JSON.stringify({ parentId, index: order }),
  })
  const settled = await settledHome(projectId, held)
  return {
    workspace: { id: wsId, parentId, order },
    shifted: [...settled.folders.map(placedFolder), ...settled.rows].filter((r) => r.id !== chatId),
  }
}

export async function placeWorkspace(
  wsId: string,
  placement: WorkspacePlacement,
): Promise<WorkspaceWriteResult> {
  if (isHomeWorkspace(wsId)) return placeHomeWorkspace(wsId, placement)
  const raw = await apiFetch<{ workspace: RawPlacedRow; shifted?: RawPlacedRow[] }>(
    `${workspaceBase(wsId)}/placement`,
    { method: PATCH, headers: JSON_HEADERS, body: placementBody(placement) },
  )
  return { workspace: toPlacedRow(raw.workspace), shifted: (raw.shifted ?? []).map(toPlacedRow) }
}

interface FolderPlacement {
  name?: string
  parentId?: string
  order?: number
}

interface SpaceFolderWire {
  id: string
  parentId?: string
  order: number
  style?: { label?: string }
}

interface SpaceTreeWire {
  folders: SpaceFolderWire[]
  threads: { thread: string; folderId?: string; order: number }[]
}

interface SettledHome {
  all: FolderDTO[]
  folders: FolderDTO[]
  rows: PlacedRow[]
}

function folderFromSpaceWire(raw: SpaceFolderWire, projectId: string): FolderDTO {
  return {
    id: raw.id,
    repoId: '',
    projectId,
    parentId: raw.parentId ?? '',
    name: raw.style?.label ?? '',
    order: raw.order,
  }
}

function placedFolder(folder: FolderDTO): PlacedRow {
  return { id: folder.id, parentId: folder.parentId ?? '', order: folder.order }
}

function moved(held: { parentId?: string; order: number } | undefined, row: PlacedRow): boolean {
  return held !== undefined && ((held.parentId ?? '') !== row.parentId || held.order !== row.order)
}

function movedRows(
  held: Map<string, { parentId?: string; order: number }>,
  row: PlacedRow,
): PlacedRow[] {
  return moved(held.get(row.id), row) ? [row] : []
}

async function settledHome(
  projectId: string,
  held: ReturnType<typeof getHomeTree>,
): Promise<SettledHome> {
  const tree = await apiFetch<SpaceTreeWire>(`${projectBase(projectId)}/tree`)
  const all = tree.folders.map((f) => folderFromSpaceWire(f, projectId))
  const heldFolders = new Map(held.folders.map((f) => [f.id, f]))
  const heldChats = new Map(held.chats.map((c) => [c.id, c]))
  return {
    all,
    folders: all.filter((f) => moved(heldFolders.get(f.id), placedFolder(f))),
    rows: tree.threads.flatMap((t) =>
      movedRows(heldChats, toPlacedRow({ id: t.thread, parentId: t.folderId, order: t.order })),
    ),
  }
}

interface FolderWriteResult {
  folder: FolderDTO
  shifted: FolderDTO[]
  shiftedRows: PlacedRow[]
}

function toFolderWriteResult(
  raw: { folder: ChatsFolderWireDTO; shifted?: ChatsFolderWireDTO[] },
  projectId: string,
  repoId: string,
): FolderWriteResult {
  const { folders, others } = partitionShifted(raw.shifted ?? [], projectId, repoId)
  return {
    folder: folderDTOFromWire(raw.folder, projectId, repoId),
    shifted: folders,
    shiftedRows: others.map(toPlacedRow),
  }
}

export async function createFolder(
  projectId: string,
  repoId: string,
  name: string,
  parentId: string,
): Promise<FolderWriteResult> {
  return apiFetch<{ folder: ChatsFolderWireDTO; shifted?: ChatsFolderWireDTO[] }>(
    `${repoBase(projectId, repoId)}/chats/folders`,
    {
      method: 'POST',
      headers: JSON_HEADERS,
      body: JSON.stringify({ name, parentId }),
    },
  ).then((raw) => toFolderWriteResult(raw, projectId, repoId))
}

export async function createHomeFolder(
  projectId: string,
  name: string,
  parentId: string,
): Promise<FolderWriteResult> {
  const raw = await apiFetch<SpaceFolderWire>(`${projectBase(projectId)}/folders`, {
    method: 'POST',
    headers: JSON_HEADERS,
    body: JSON.stringify({ name, parentId }),
  })
  return { folder: folderFromSpaceWire(raw, projectId), shifted: [], shiftedRows: [] }
}

export async function placeFolder(
  projectId: string,
  repoId: string,
  folderId: string,
  placement: FolderPlacement,
): Promise<FolderWriteResult> {
  return apiFetch<{ folder: ChatsFolderWireDTO; shifted?: ChatsFolderWireDTO[] }>(
    `${repoBase(projectId, repoId)}/chats/folders/${folderId}`,
    {
      method: PATCH,
      headers: JSON_HEADERS,
      body: JSON.stringify(placement),
    },
  ).then((raw) => toFolderWriteResult(raw, projectId, repoId))
}

export async function placeHomeFolder(
  projectId: string,
  folderId: string,
  placement: FolderPlacement,
): Promise<FolderWriteResult> {
  const held = getHomeTree(projectId)
  if (!held.folders.some((f) => f.id === folderId)) {
    throw new Error(`home folder ${folderId} is not held for space ${projectId}`)
  }
  await apiFetch(`${projectBase(projectId)}/folders/${encodeURIComponent(folderId)}`, {
    method: PATCH,
    headers: JSON_HEADERS,
    body: JSON.stringify(placement),
  })
  const settled = await settledHome(projectId, held)
  const folder = settled.all.find((f) => f.id === folderId)
  if (!folder) throw new Error(`home folder ${folderId} missing after write for ${projectId}`)
  return { folder, shifted: settled.folders, shiftedRows: settled.rows }
}

export async function deleteFolder(
  projectId: string,
  repoId: string,
  folderId: string,
  init?: RequestInit,
): Promise<FolderDTO[]> {
  return apiFetch<{ shifted?: ChatsFolderWireDTO[] } | null>(
    `${repoBase(projectId, repoId)}/chats/folders/${folderId}`,
    { method: 'DELETE', ...init },
  ).then((raw) => partitionShifted(raw?.shifted ?? [], projectId, repoId).folders)
}

export async function deleteHomeFolder(
  projectId: string,
  folderId: string,
  init?: RequestInit,
): Promise<FolderDTO[]> {
  const held = getHomeTree(projectId)
  await apiFetch(`${projectBase(projectId)}/folders/${encodeURIComponent(folderId)}`, {
    method: 'DELETE',
    ...init,
  })
  return (await settledHome(projectId, held)).folders
}

interface RepoPlacement {
  order?: number
  folderId?: string
}

export async function placeRepo(
  projectId: string,
  repoId: string,
  placement: RepoPlacement,
): Promise<void> {
  return apiFetch(repoBase(projectId, repoId), {
    method: PATCH,
    headers: JSON_HEADERS,
    body: JSON.stringify(placement),
  })
}
