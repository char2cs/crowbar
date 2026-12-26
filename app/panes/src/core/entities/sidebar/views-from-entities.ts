import type { EntityState } from '@/core/entities/entity/entity-state'
import { deletingThreads, operationsState } from '@/core/entities/operation/list/operations'
import type { Operation } from '@/core/entities/operation/operation'
import { isHostSynced } from '@/core/entities/sidebar/host-synced'
import type { LiveChat } from '@/core/entities/wire/live-chat'
import { shownRoots } from '@/core/entities/sidebar/shown-root'
import type { SidebarViews } from '@/core/entities/sidebar/sidebar-views'
import { pendingThreads } from '@/core/entities/sidebar/tree/pending-thread'
import { spaceTree } from '@/core/entities/sidebar/tree/space-tree'
import { type TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import type { Space } from '@/core/entities/wire/space'
import type { HostedSpace } from '@/core/entities/hosted-space'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'
import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { hostDirectory } from '@/core/stream/host-directory'

function hostRank(hostId: string): number {
  if (hostId === LOCAL_HOST_ID) return -1
  const index = hostDirectory()
    .hosts()
    .findIndex((host) => host.id === hostId)
  return index === -1 ? Number.MAX_SAFE_INTEGER : index
}

function byOrder(a: HostedSpace, b: HostedSpace): number {
  const h = hostRank(a.hostId) - hostRank(b.hostId)
  if (h !== 0) return h
  const d = a.order - b.order
  if (d !== 0) return d
  return a.id < b.id ? -1 : a.id > b.id ? 1 : 0
}

function hostedSpaceOf([key, { data }]: [string, { data: Space }]): HostedSpace {
  return { ...data, hostId: splitHostKey(key).hostId }
}

interface Parts {
  id: string
  thread?: Thread
  chat?: LiveChat
}

const NO_LIVE = {
  liveRunnerId: '',
  terminalSessionId: '',
  activeProviderId: '',
  version: 0,
  phase: 'dormant',
} as const

function placedBy(thread: Thread | undefined) {
  if (!thread) return { parentId: '', order: 0 }
  return { parentId: thread.parentThreadId || thread.folderId || '', order: thread.order }
}

function liveOf({ thread, chat }: Parts) {
  if (chat) return chat
  if (!thread) return NO_LIVE
  return {
    ...NO_LIVE,
    liveRunnerId: thread.liveRunnerId ?? '',
    activeProviderId: thread.provider,
  }
}

export function chatViewOf({ id, thread, chat }: Parts): AgentChat {
  const live: Partial<LiveChat> = liveOf({ id, thread, chat })
  return {
    id,
    workspaceId: id,
    title: thread?.title ?? chat?.title ?? '',
    liveRunnerId: live.liveRunnerId ?? '',
    terminalSessionId: live.terminalSessionId ?? '',
    surface: live.surface,
    activeProviderId: live.activeProviderId ?? '',
    working: chat?.working ?? thread?.state === 'running',
    createdAt: thread?.createdAt ?? chat?.createdAt ?? '',
    version: live.version ?? 0,
    phase: live.phase ?? 'dormant',
    ...placedBy(thread),
    model: live.model ?? '',
    effort: live.effort ?? '',
    launchModel: live.launchModel ?? '',
    launchEffort: live.launchEffort ?? '',
    permissionLevel: live.permissionLevel,
    terminalWait: live.terminalWait,
    pendingMove: live.pendingMove,
  }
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

function reconcileRecord<T extends object>(
  held: Record<string, T>,
  incoming: Record<string, T>,
): Record<string, T> {
  const merged = Object.fromEntries(
    Object.entries(incoming).map(([id, row]) => {
      const current = held[id]
      return [id, current && isSameRow(current, row) ? current : row]
    }),
  )
  const keys = Object.keys(merged)
  const same = keys.length === Object.keys(held).length && keys.every((k) => held[k] === merged[k])
  return same ? held : merged
}

const EMPTY_TREE: TreeRow[] = []

function reconcile(previous: SidebarViews | undefined, next: SidebarViews): SidebarViews {
  if (!previous) return next
  const trees = Object.fromEntries(
    Object.entries(next.trees).map(([id, rows]) => [
      id,
      reconcileRows(previous.trees[id] ?? EMPTY_TREE, rows),
    ]),
  )
  return {
    ...next,
    spaces: reconcileRows(previous.spaces, next.spaces),
    roots: reconcileRecord(previous.roots, next.roots),
    chats: reconcileRecord(previous.chats, next.chats),
    trees,
  }
}

interface Filed<T> {
  hostId: string
  data: T
}

function filedBySpace<T extends { spaceId: string }>(
  records: Record<string, { data: T }>,
): Map<string, Filed<T>[]> {
  const bySpace = new Map<string, Filed<T>[]>()
  for (const [key, { data }] of Object.entries(records)) {
    const rows = bySpace.get(data.spaceId) ?? []
    bySpace.set(data.spaceId, rows)
    rows.push({ hostId: splitHostKey(key).hostId, data })
  }
  return bySpace
}

const onHost = <T>(rows: Filed<T>[] | undefined, hostId: string): T[] =>
  (rows ?? []).flatMap((row) => (row.hostId === hostId ? [row.data] : []))

function treesOf(s: EntityState, spaces: HostedSpace[]): Record<string, TreeRow[]> {
  const folders = filedBySpace<Folder>(s.byKind.folder)
  const threads = filedBySpace<Thread>(s.byKind.thread)
  const state = operationsState()
  const ops: Operation[] = Object.values(state.ops)
  const deleting = deletingThreads(state)
  return Object.fromEntries(
    spaces.map(({ id, hostId }) => [
      id,
      spaceTree(
        onHost(folders.get(id), hostId),
        onHost(threads.get(id), hostId).filter((thread) => !deleting.has(thread.thread)),
        pendingThreads(ops, id).filter((pending) => !deleting.has(pending.id)),
      ),
    ]),
  )
}

function chatsOf(s: EntityState): Record<string, AgentChat> {
  const { thread: threads, chat: chats } = s.byKind
  const keys = new Set([...Object.keys(threads), ...Object.keys(chats)])
  return Object.fromEntries(
    [...keys].map((key) => {
      const { hostId, id } = splitHostKey(key)
      const at = entityKey(hostId, id)
      return [id, chatViewOf({ id, thread: threads[at]?.data, chat: chats[at]?.data })]
    }),
  )
}

function derive(s: EntityState): SidebarViews {
  const chats = chatsOf(s)
  const byRunner: Record<string, string> = {}
  for (const chat of Object.values(chats)) {
    if (chat.liveRunnerId) byRunner[chat.liveRunnerId] = chat.id
  }
  const byId = new Map<string, HostedSpace>()
  for (const space of Object.entries(s.byKind.space).map(hostedSpaceOf).sort(byOrder)) {
    if (!byId.has(space.id)) byId.set(space.id, space)
  }
  const spaces = [...byId.values()]
  return {
    spaces,
    roots: shownRoots(s),
    trees: treesOf(s, spaces),
    chats,
    byRunner,
    synced: isHostSynced(s, LOCAL_HOST_ID),
  }
}

function viewKey(s: EntityState): unknown[] {
  const k = s.byKind
  return [
    k.space,
    k.thread,
    k.chat,
    k.folder,
    operationsState().ops,
    isHostSynced(s, LOCAL_HOST_ID),
    hostDirectory().hosts(),
  ]
}

function sameKey(held: unknown[], key: unknown[]): boolean {
  return held.length === key.length && held.every((part, i) => part === key[i])
}

export function createViewsFromEntities(): (s: EntityState) => SidebarViews {
  let memo: { key: unknown[]; views: SidebarViews } | undefined
  return (s) => {
    const key = viewKey(s)
    if (memo && sameKey(memo.key, key)) return memo.views
    memo = { key, views: reconcile(memo?.views, derive(s)) }
    return memo.views
  }
}
