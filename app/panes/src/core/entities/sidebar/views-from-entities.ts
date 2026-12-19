<<<<<<< HEAD:app/panes/src/core/entities/sidebar/views-from-entities.ts
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { ChatEntity } from '@/core/entities/chat/chat-entity'
import type { Chat } from '@/core/entities/chat/chat'
import { EMPTY_HOME_TREE, type HomeTree } from '@/core/entities/sidebar/home-tree'
import type { SidebarViews } from '@/core/entities/sidebar/sidebar-views'
import { mapChat } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
=======
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { ChatEntity } from '@/core/entities/chat/chat-entity'
import type { Chat } from '@/core/entities/chat/chat'
import { EMPTY_HOME_TREE, type HomeTree } from '@/core/entities/sidebar/home-tree'
import type { SidebarViews } from '@/core/entities/sidebar/sidebar-views'
import { mapChat } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/core/entities/views-from-entities.ts
import { sortByPlacement, toSidebarChat, toSidebarFolder } from '@/lib/store/sidebar-rows'
import type { Project } from '@/lib/project/project'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'

function hostRank(hostId: string): number {
  if (hostId === LOCAL_HOST.id) return -1
  const index = useHostConfigStore.getState().hosts.findIndex((host) => host.id === hostId)
  return index === -1 ? Number.MAX_SAFE_INTEGER : index
}

function byOrder(a: Project, b: Project): number {
  const h = hostRank(a.hostId) - hostRank(b.hostId)
  if (h !== 0) return h
  const d = (a.order ?? 0) - (b.order ?? 0)
  if (d !== 0) return d
  return a.id < b.id ? -1 : a.id > b.id ? 1 : 0
}

function sidebarChat(chat: ChatEntity): Chat {
  return toSidebarChat({
    id: chat.id,
    repoId: chat.repoId,
    projectId: chat.projectId,
    type: chat.type,
    workspaceId: chat.workspaceId ?? '',
    parentId: chat.parentId ?? '',
    title: chat.title,
    order: chat.order ?? 0,
    createdAt: chat.createdAt,
  })
}

const agentChats = new WeakMap<object, AgentChat>()

function agentChatOf(record: { data: ChatEntity }): AgentChat {
  let chat = agentChats.get(record)
  if (!chat) agentChats.set(record, (chat = mapChat(record.data)))
  return chat
}

function isSameRow<T extends object>(existing: T, incoming: T): boolean {
  const keys = Object.keys(incoming) as Array<keyof T>
  return (
    keys.length === Object.keys(existing).length && keys.every((k) => existing[k] === incoming[k])
  )
}

function reconcileRows<T extends { id: string }>(existing: readonly T[], incoming: T[]): T[] {
  const byId = new Map(existing.map((row) => [row.id, row]))
  const next = incoming.map((row) => {
    const current = byId.get(row.id)
    return current && isSameRow(current, row) ? current : row
  })
  return next.length === existing.length && next.every((row, i) => row === existing[i])
    ? (existing as T[])
    : next
}

function reconcileWorkspaces(
  held: Record<string, WorkspaceDto>,
  incoming: Record<string, WorkspaceDto>,
): Record<string, WorkspaceDto> {
  const keys = Object.keys(incoming)
  const same =
    keys.length === Object.keys(held).length && keys.every((k) => held[k] === incoming[k])
  return same ? held : incoming
}

function reconcile(previous: SidebarViews | undefined, next: SidebarViews): SidebarViews {
  if (!previous) return next
  const homeTrees: Record<string, HomeTree> = {}
  for (const [id, tree] of Object.entries(next.homeTrees)) {
    const held = previous.homeTrees[id] ?? EMPTY_HOME_TREE
    const chats = reconcileRows(held.chats, tree.chats)
    const folders = reconcileRows(held.folders, tree.folders)
    homeTrees[id] = chats === held.chats && folders === held.folders ? held : { chats, folders }
  }
  return {
    ...next,
    projects: reconcileRows(previous.projects, next.projects),
    workspaces: reconcileWorkspaces(previous.workspaces, next.workspaces),
    homeTrees,
  }
}

function derive(s: EntityState): SidebarViews {
  const k = s.byKind
  const workspaces: WorkspaceDto[] = Object.values(k.workspace).map((r) => r.data)
  const homeTrees: Record<string, HomeTree> = {}
  const home = (projectId: string): HomeTree =>
    (homeTrees[projectId] ??= { chats: [], folders: [] })
  for (const data of sortByPlacement(Object.values(k.folder).map((r) => r.data))) {
    home(data.projectId).folders.push(toSidebarFolder(data))
  }
  const chats: Record<string, AgentChat> = {}
  const byRunner: Record<string, string> = {}
  for (const record of Object.values(k.chat)) {
    const chat = agentChatOf(record)
    chats[chat.id] = chat
    if (chat.liveRunnerId) byRunner[chat.liveRunnerId] = chat.id
  }
  for (const data of sortByPlacement(Object.values(k.chat).map((r) => r.data))) {
    home(data.projectId).chats.push(sidebarChat(data))
  }
  const seen = new Set<string>()
  const projects = Object.values(k.project)
    .map((r) => r.data)
    .sort(byOrder)
    .filter((p) => !seen.has(p.id) && !!seen.add(p.id))
  for (const p of projects) home(p.id)
  return {
    projects,
    workspaces: Object.fromEntries(workspaces.map((w) => [w.id, w])),
    homeTrees,
    chats,
    byRunner,
    synced: !!s.loaded.projects,
  }
}

function viewKey(s: EntityState): unknown[] {
  const k = s.byKind
  return [
    k.project,
    k.workspace,
    k.chat,
    k.folder,
    !!s.loaded.projects,
    useHostConfigStore.getState().hosts,
  ]
}

function sameKey(held: unknown[], key: unknown[]): boolean {
  return held.length === key.length && held.every((part, i) => part === key[i])
}

function memoizedViews(): (s: EntityState) => SidebarViews {
  let memo: { key: unknown[]; views: SidebarViews } | undefined
  return (s) => {
    const key = viewKey(s)
    if (memo && sameKey(memo.key, key)) return memo.views
    memo = { key, views: reconcile(memo?.views, derive(s)) }
    return memo.views
  }
}

export const viewsFromEntities = memoizedViews()
