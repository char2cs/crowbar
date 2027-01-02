import { useSyncExternalStore } from 'react'
import { createStore } from 'zustand'
import { hostSources } from '@/lib/host/host-sources'
import { recalledThread } from '@/lib/host/thread-recall'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import type { HostUnavailable } from '@/lib/host/availability/host-unavailable'
import type { HostKey } from '@/lib/host/host-key'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { EntityState } from '@/core/entities/entity/entity-state'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'
import { isHostSynced } from '@/core/entities/sidebar/host-synced'
import { spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import { useLocalOperationsStore } from '@/lib/store/local-operations'

export type { HostKey } from '@/lib/host/host-key'

type Resolution = { hostId: string } | { reason: string; projectId?: string }

const unresolved = (reason: string, projectId?: string): Resolution => ({ reason, projectId })

const listed = isHostSynced

export function unreadHosts(): string[] {
  const s = entityStore.getState()
  return hostSources()
    .hostIds()
    .filter((hostId) => !listed(s, hostId))
}

function listsLoaded(s: EntityState): boolean {
  const sources = hostSources()
  const localDaemon = sources.hasLocalDaemon()
  if (localDaemon && !listed(s, LOCAL_HOST_ID)) return false
  const hosts = sources.hostIds()
  const up = (hostId: string) => sources.statusOf(hostId) === 'up'
  if (hosts.some((hostId) => up(hostId) && !listed(s, hostId))) return false
  return localDaemon || hosts.some((hostId) => listed(s, hostId))
}

const loaded = () => listsLoaded(entityStore.getState())

const WORKSPACE = 'workspace'
const SPACE = 'space'
const PROJECT = 'project'
const HOST_ID = 'hostId'

type Placed = 'thread' | 'chat'
const THREAD: Placed = 'thread'
type Held = Placed | typeof SPACE
interface Holders {
  records: object
  byId: Readonly<Record<string, readonly string[]>>
}

const holders = createStore<Partial<Record<Held, Holders>>>()(() => ({}))

function indexHolders(records: object): Holders {
  const byId: Record<string, string[]> = Object.create(null)
  for (const key of Object.keys(records)) {
    const { hostId, id } = splitHostKey(key)
    byId[id] = [...(byId[id] ?? []), hostId]
  }
  return { records, byId }
}

function hostsHolding(s: EntityState, kind: Held, id: string): readonly string[] {
  const records = s.byKind[kind]
  const held = holders.getState()[kind]
  const index = held?.records === records ? held : indexHolders(records)
  if (index !== held) holders.setState({ [kind]: index })
  return index.byId[id] ?? []
}

function noRemoteEntityCanExist(): boolean {
  if (hostSources().hasPairedRemote()) return false
  const spaces = Object.keys(entityStore.getState().byKind.space)
  return !spaces.some((key) => splitHostKey(key).hostId !== LOCAL_HOST_ID)
}

function absentEntity(reason: string, projectId?: string): Resolution {
  return noRemoteEntityCanExist() ? { hostId: LOCAL_HOST_ID } : unresolved(reason, projectId)
}

function ownerOf(entity: string, hostIds: readonly string[], projectId?: string): Resolution {
  if (hostIds.length > 1) {
    return unresolved(
      `the ${entity} exists on more than one host (${hostIds.join(', ')})`,
      projectId,
    )
  }
  const [hostId] = hostIds
  const configured = hostSources().hostIds().includes(hostId)
  if (hostId === LOCAL_HOST_ID || configured) return { hostId }
  return unresolved(`its host "${hostId}" is not configured`, projectId)
}

function resolveProjectHost(projectId: string): Resolution {
  const hostIds = hostsHolding(entityStore.getState(), SPACE, projectId)
  if (hostIds.length === 0) {
    return absentEntity(
      loaded() ? 'the project is not in the project list' : 'the project list is not loaded',
    )
  }
  return ownerOf(PROJECT, hostIds)
}

function heldOwner(kind: Placed, id: string): Resolution | null {
  const s = entityStore.getState()
  const hostIds = hostsHolding(s, kind, id)
  if (hostIds.length === 0) return null
  const spaceId = s.byKind[kind][entityKey(hostIds[0] ?? '', id)]?.data.spaceId
  return ownerOf(kind, hostIds, spaceId)
}

function recalledOwner(wsId: string): Resolution | null {
  const recalled = recalledThread(wsId)
  if (!recalled || listed(entityStore.getState(), recalled.hostId)) return null
  return ownerOf(THREAD, [recalled.hostId], recalled.spaceId)
}

function resolveWorkspaceHost(wsId: string): Resolution {
  const held = wsId
    ? (heldOwner(THREAD, wsId) ?? heldOwner('chat', wsId) ?? recalledOwner(wsId))
    : null
  if (held) return held
  const spaceId = spaceOfKey(wsId)
  if (!spaceId) return absentEntity('no thread or space of that id is listed')
  const space = resolveProjectHost(spaceId)
  return HOST_ID in space ? space : unresolved(space.reason, spaceId)
}

function resolveChatHost(chatId: string): Resolution {
  return resolveWorkspaceHost(chatId)
}

function notResolved(
  entity: HostNotResolvedError['entity'],
  id: string,
  { reason, projectId }: { reason: string; projectId?: string },
): HostNotResolvedError {
  const project = entity === PROJECT ? id : projectId
  const unavailable = project === undefined ? null : hostUnavailability({ projectId: project })
  return new HostNotResolvedError(entity, id, reason, projectId, unavailable)
}

export function hostIdForProject(projectId: string): string {
  const resolved = resolveProjectHost(projectId)
  if (!(HOST_ID in resolved)) throw notResolved(PROJECT, projectId, resolved)
  return resolved.hostId
}

export function hostIdForWorkspace(wsId: string): string {
  const resolved = resolveWorkspaceHost(wsId)
  if (!(HOST_ID in resolved)) throw notResolved(WORKSPACE, wsId, resolved)
  return resolved.hostId
}

export function chatHostOf(chatId: string): string | null {
  const resolved = resolveChatHost(chatId)
  return HOST_ID in resolved ? resolved.hostId : null
}

const subscribeChatResolution = (onChange: () => void) => subscribeHostResolution(onChange)

export function useChatHost(chatId: string): string | null {
  return useSyncExternalStore(subscribeChatResolution, () => chatHostOf(chatId))
}

export function resolvedHostOf(key: HostKey): string | null {
  const resolved =
    key.wsId !== undefined ? resolveWorkspaceHost(key.wsId) : resolveProjectHost(key.projectId)
  return HOST_ID in resolved ? resolved.hostId : null
}

export function isHostResolved(key: HostKey): boolean {
  const resolved =
    key.wsId !== undefined ? resolveWorkspaceHost(key.wsId) : resolveProjectHost(key.projectId)
  return HOST_ID in resolved
}

export function subscribeHostResolution(onChange: () => void): () => void {
  const sources = hostSources()
  const stops = [
    sources.subscribeHosts(onChange),
    entityStore.subscribe(onChange),
    sources.subscribeStatuses(onChange),
  ]
  stops.push(useLocalOperationsStore.subscribe(onChange))
  return () => stops.forEach((stop) => stop())
}

export function useResolvedHost(key: HostKey): string | null {
  return useSyncExternalStore(subscribeHostResolution, () => resolvedHostOf(key))
}

export function useKeyListed(key: string): boolean {
  return useSyncExternalStore(subscribeHostResolution, () => spaceOfKey(key) !== undefined)
}

export function useWorkspaceIsLocal(wsId: string): boolean {
  return useResolvedHost({ wsId }) === LOCAL_HOST_ID
}

export function useHostResolved(key: HostKey): boolean {
  return useResolvedHost(key) !== null
}

function unplacedProject(key: HostKey): string | null {
  if (!loaded() || isHostResolved(key)) return null
  return (key.wsId !== undefined ? spaceOfKey(key.wsId) : key.projectId) ?? null
}

function heldProject(projectId: string): boolean {
  return hostsHolding(entityStore.getState(), SPACE, projectId).length > 0
}

export function isProjectGone(projectId: string): boolean {
  if (!loaded() || heldProject(projectId)) return false
  return unreadHosts().length === 0
}

export function hostUnavailability(key: HostKey): HostUnavailable | null {
  const projectId = unplacedProject(key)
  if (projectId === null) return null
  if (heldProject(projectId)) return 'host-unavailable'
  return isProjectGone(projectId) ? 'project-missing' : null
}
