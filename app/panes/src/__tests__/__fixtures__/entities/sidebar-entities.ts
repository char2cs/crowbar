import { entityStore } from '@/core/entities/entity/entity-store'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { StoredKind } from '@/core/entities/entity/stored-kind'
import { entityKey, hostScope, splitHostKey } from '@/core/stream/scope/host-scope'
import type { LiveChat } from '@/core/entities/wire/chat'
import type { Folder as FolderRecord } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import type { ChatType } from '@/lib/dto/chat/chat-type'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { HostedSpace } from '@/core/entities/wire/space'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'

type WorkspaceStatus =
  'new' | 'locked' | 'pr-conflicts' | 'deleted' | 'pr-merged' | 'pr-open' | 'pr-closed'

export interface Folder {
  id: string
  repoId?: string
  parentId?: string
  name: string
  order: number
  createdAt?: string
}

export interface Chat {
  id: string
  repoId?: string
  type?: ChatType
  parentId?: string
  workspaceId?: string
  ownsFolder?: boolean
  title: string
  order: number
  createdAt?: string
}

export interface Workspace {
  id: string
  branch: string
  parentId?: string
  folderId?: string
  order?: number
  createdAt?: string
  status?: WorkspaceStatus
  added?: number
  deleted?: number
  age: string
  working?: boolean
  mergeConflicts?: boolean
  prUrl?: string
  localPath?: string
  heldByPath?: string
  provisioning?: WorkspaceDto['provisioning']
  owningChatId?: string
}

export interface Repo {
  id: string
  projectId?: string
  order?: number
  folderId?: string
  name: string
  avatarLabel: string
  avatarColor: string
  avatarURL?: string
  workspaces: Workspace[]
  folders?: Folder[]
  chats?: Chat[]
  defaultWorkspaceId?: string
  defaultWorkspaceStatus?: WorkspaceStatus
  defaultOwningChatId?: string
  defaultWorking?: boolean
  localPath?: string
  deleting?: boolean
}

export interface ChatEntity extends LiveChat {
  projectId: string
  repoId: string
  workspaceId: string
  parentId: string
  order: number
}

export interface FolderRow {
  id: string
  projectId: string
  repoId?: string
  parentId?: string
  name: string
  order: number
}

type Stored<K extends StoredKind> = EntityState['byKind'][K][string]['data']

type EntityOf<K extends StoredKind> = K extends 'chat'
  ? ChatEntity | LiveChat
  : K extends 'folder'
    ? FolderRow | FolderRecord
    : Stored<K>

let v = 0

export function resetEntities(): void {
  entityStore.setState(entityStore.getInitialState(), true)
}

function threadOf(chat: ChatEntity): Thread {
  const held = entityStore.getState().byKind.folder[chat.parentId]
  return threadRecord({
    thread: chat.id,
    spaceId: chat.projectId,
    title: chat.title,
    order: chat.order,
    createdAt: chat.createdAt,
    state: chat.working ? 'running' : 'ready',
    ...(chat.liveRunnerId && { liveRunnerId: chat.liveRunnerId }),
    ...(chat.parentId && (held ? { folderId: chat.parentId } : { parentThreadId: chat.parentId })),
  })
}

function folderOf(row: FolderRow | FolderRecord): FolderRecord {
  if (!('name' in row)) return row
  return folderRecord({
    id: row.id,
    spaceId: row.projectId,
    parentId: row.parentId ?? '',
    order: row.order,
    style: { label: row.name },
  })
}

function isChatFixture(row: unknown): row is ChatEntity {
  return typeof row === 'object' && row !== null && 'projectId' in row && 'phase' in row
}

function storedRows(kind: StoredKind, row: unknown): [StoredKind, unknown][] {
  if (kind === 'folder') return [['folder', folderOf(row as FolderRow)]]
  if (kind !== 'chat' || !isChatFixture(row)) return [[kind, row]]
  const {
    projectId,
    repoId: _repo,
    workspaceId: _ws,
    parentId: _parent,
    order: _order,
    ...live
  } = row
  return [
    ['chat', { ...live, spaceId: projectId }],
    ['thread', threadOf(row)],
  ]
}

const rowId = (row: unknown) => {
  const record = row as { id?: string; thread?: string }
  return record.id ?? record.thread ?? ''
}

export function putEntities<K extends StoredKind>(
  kind: K,
  rows: readonly EntityOf<K>[],
  hostId = 'local',
): void {
  entityStore.setState((s) => {
    const byKind = { ...s.byKind } as Record<StoredKind, Record<string, unknown>>
    for (const [stored, data] of rows.flatMap((row) => storedRows(kind, row))) {
      byKind[stored] = { ...byKind[stored], [entityKey(hostId, rowId(data))]: { v: ++v, data } }
    }
    return { byKind: byKind as EntityState['byKind'] }
  })
}

export function forgetEntities(kind: StoredKind, keys: readonly string[]): void {
  entityStore.setState((s) => {
    const byKind = { ...s.byKind } as Record<StoredKind, Record<string, unknown>>
    for (const stored of kind === 'chat' ? (['chat', 'thread'] as const) : [kind]) {
      const next = { ...byKind[stored] }
      for (const key of keys) delete next[key]
      byKind[stored] = next
    }
    return { byKind: byKind as EntityState['byKind'] }
  })
}

export function markProjectsSynced(hostId = 'local'): void {
  const held = Object.keys(entityStore.getState().byKind.space)
    .map(splitHostKey)
    .filter((space) => space.hostId === hostId)
  const scopes = ['spaces', ...held.map((space) => `space:${space.id}`)].map((scope) =>
    hostScope(hostId, scope),
  )
  const flags = Object.fromEntries(scopes.map((scope) => [scope, true as const]))
  entityStore.setState((s) => ({
    synced: { ...s.synced, ...flags },
    loaded: { ...s.loaded, ...flags },
  }))
}

export function projectDTO(over: Partial<HostedSpace> & { id: string }): HostedSpace {
  return { name: over.id, root: `/${over.id}`, order: 0, hostId: 'local', ...over }
}

export function workspaceDTO(over: Partial<WorkspaceDto> & { id: string }): WorkspaceDto {
  return {
    repoId: '',
    projectId: 'p1',
    parentId: '',
    status: '' as WorkspaceDto['status'],
    working: false,
    added: 0,
    deleted: 0,
    mergeConflicts: false,
    prUrl: '',
    prTitle: '',
    provisioning: 'provisioned',
    ...over,
  }
}

export function chatEntity(over: Partial<ChatEntity> & { id: string }): ChatEntity {
  return {
    projectId: 'p1',
    spaceId: over.projectId ?? 'p1',
    repoId: '',
    workspaceId: '',
    title: '',
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: '',
    working: false,
    createdAt: '2026-01-01T00:00:00Z',
    version: 1,
    phase: 'dormant',
    parentId: '',
    order: 0,
    ...over,
  }
}

function fromWorkspace(repo: Repo, ws: Workspace): WorkspaceDto {
  return workspaceDTO({
    id: ws.id,
    repoId: repo.id,
    projectId: repo.projectId ?? '',
    parentId: ws.parentId ?? '',
    status: (ws.status ?? '') as WorkspaceDto['status'],
    working: ws.working ?? false,
    added: ws.added ?? 0,
    deleted: ws.deleted ?? 0,
    mergeConflicts: ws.mergeConflicts ?? false,
    prUrl: ws.prUrl ?? '',
    ...(ws.provisioning && { provisioning: ws.provisioning }),
    ...(ws.localPath && { localPath: ws.localPath }),
    ...(ws.heldByPath && { heldByPath: ws.heldByPath }),
    folderId: ws.folderId ?? '',
    order: ws.order ?? 0,
    ...(ws.createdAt && { createdAt: ws.createdAt }),
    owningChatId: ws.owningChatId ?? '',
  })
}

function fromFolder(projectId: string, f: Folder): FolderRow {
  return {
    id: f.id,
    repoId: f.repoId ?? '',
    projectId,
    parentId: f.parentId ?? '',
    name: f.name,
    order: f.order ?? 0,
  }
}

function fromChat(projectId: string, repoId: string, c: Chat): ChatEntity {
  return chatEntity({
    id: c.id,
    projectId,
    repoId,
    workspaceId: c.workspaceId ?? '',
    parentId: c.parentId ?? '',
    title: c.title,
    order: c.order ?? 0,
    ...(c.createdAt && { createdAt: c.createdAt }),
  })
}

function fromRepo(repo: Repo): {
  repo: RepoDto
  workspaces: WorkspaceDto[]
  folders: FolderRow[]
  chats: ChatEntity[]
} {
  const projectId = repo.projectId ?? ''
  const workspaces = repo.workspaces.map((ws) => fromWorkspace(repo, ws))
  if (repo.defaultWorkspaceId && !workspaces.some((w) => w.id === repo.defaultWorkspaceId)) {
    workspaces.push(
      workspaceDTO({
        id: repo.defaultWorkspaceId,
        repoId: repo.id,
        projectId,
        isDefault: true,
        status: (repo.defaultWorkspaceStatus ?? '') as WorkspaceDto['status'],
        working: repo.defaultWorking ?? false,
        owningChatId: repo.defaultOwningChatId ?? '',
      }),
    )
  }
  for (const c of repo.chats ?? []) {
    const ws = workspaces.find((w) => w.id === c.workspaceId)
    if (c.ownsFolder && ws && !ws.owningChatId) ws.owningChatId = c.id
  }
  return {
    repo: {
      id: repo.id,
      projectId,
      name: repo.name ?? repo.id,
      path: repo.localPath ?? '',
      avatarLabel: repo.avatarLabel ?? '',
      avatarColor: repo.avatarColor ?? '',
      avatarUrl: '',
      avatarEmoji: '',
      order: repo.order ?? 0,
      folderId: repo.folderId ?? '',
      ...(repo.deleting && { deleting: true }),
    },
    workspaces,
    folders: (repo.folders ?? []).map((f) => fromFolder(projectId, f)),
    chats: (repo.chats ?? []).map((c) => fromChat(projectId, repo.id, c)),
  }
}

type Rows = { [K in StoredKind]?: (row: Stored<K>) => boolean }

function replaceEntities(
  drop: Rows,
  rows: { [K in StoredKind]?: readonly EntityOf<K>[] },
  hostId?: string,
): void {
  entityStore.setState((s) => {
    const byKind = { ...s.byKind } as Record<StoredKind, Record<string, unknown>>
    for (const kind of Object.keys(drop) as StoredKind[]) {
      const gone = drop[kind] as (row: unknown) => boolean
      byKind[kind] = Object.fromEntries(
        Object.entries(byKind[kind]).filter(([, held]) => !gone((held as { data: unknown }).data)),
      )
    }
    return { byKind: byKind as EntityState['byKind'] }
  })
  for (const kind of Object.keys(rows) as StoredKind[]) {
    for (const row of (rows[kind] ?? []) as unknown as readonly { hostId?: string }[]) {
      putEntities(kind, [row as never], row.hostId ?? hostId ?? 'local')
    }
  }
  markProjectsSynced()
}

export function seedRepos(repos: readonly Repo[]): void {
  const parts = repos.map(fromRepo)
  replaceEntities(
    {
      repo: () => true,
      workspace: (w) => !!w.repoId,
      folder: () => true,
      chat: () => true,
      thread: () => true,
    },
    {
      repo: parts.map((p) => p.repo),
      workspace: parts.flatMap((p) => p.workspaces),
      folder: parts.flatMap((p) => p.folders),
      chat: parts.flatMap((p) => p.chats),
    },
  )
}

export function seedHomeTree(
  projectId: string,
  tree: { chats?: Chat[]; folders?: Folder[] },
): void {
  const home = (row: { spaceId: string }) => row.spaceId === projectId
  const listed = Object.entries(entityStore.getState().byKind.space).find(
    ([, s]) => s.data.id === projectId,
  )
  const hostId = listed ? splitHostKey(listed[0]).hostId : 'local'
  if (!listed) putEntities('space', [projectDTO({ id: projectId })])
  replaceEntities(
    { folder: home, chat: home, thread: home },
    {
      folder: (tree.folders ?? []).map((f) => fromFolder(projectId, { ...f, repoId: '' })),
      chat: (tree.chats ?? []).map((c) => fromChat(projectId, '', c)),
    },
    hostId,
  )
}

export function seedHome(projectId: string, wsId: string, over: Partial<WorkspaceDto> = {}): void {
  replaceEntities(
    { workspace: (w) => w.projectId === projectId && !w.repoId },
    { workspace: [workspaceDTO({ id: wsId, projectId, ...over })] },
  )
}

export function seedProjects(projects: readonly HostedSpace[]): void {
  replaceEntities({ space: () => true }, { space: projects })
}

export function threadAt(id: string, path: string, spaceId = 'p1'): void {
  putEntities('folder', [folderRecord({ id: `f-${id}`, spaceId, path })])
  putEntities('thread', [threadRecord({ thread: id, spaceId, folderId: `f-${id}` })])
}
