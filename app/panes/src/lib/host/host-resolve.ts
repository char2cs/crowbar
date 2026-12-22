import { useCallback, useSyncExternalStore } from 'react'
import { hostSources } from '@/lib/host/host-sources'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import type { HostUnavailable } from '@/lib/host/availability/host-unavailable'
import type { HostKey } from '@/lib/host/host-key'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { EntityState } from '@/core/entities/entity/entity-state'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'
import { isHostSynced } from '@/core/entities/selection/host-synced'
import {
  getWorkspaceIdOwnedByChat,
  getWorkspaceScope,
  subscribeToWorkspaceScope,
} from '@/lib/workspace/scope/workspace-scope'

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

type Placed = typeof WORKSPACE | 'thread' | 'chat'
type Held = Placed | typeof SPACE
const holders = new WeakMap<object, Map<string, string[]>>()

function indexHolders(records: object): Map<string, string[]> {
  const byId = new Map<string, string[]>()
  for (const key of Object.keys(records)) {
    const { hostId, id } = splitHostKey(key)
    byId.set(id, [...(byId.get(id) ?? []), hostId])
  }
  return byId
}

function hostsHolding(s: EntityState, kind: Held, id: string): string[] {
  const records = s.byKind[kind]
  const byId = holders.get(records) ?? indexHolders(records)
  holders.set(records, byId)
  return byId.get(id) ?? []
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

function spaceOfHeld(s: EntityState, kind: Placed, key: string): string | undefined {
  if (kind === WORKSPACE) return s.byKind.workspace[key]?.data.projectId
  return s.byKind[kind][key]?.data.spaceId
}

function heldOwner(kind: Placed, id: string): Resolution | null {
  const s = entityStore.getState()
  const hostIds = hostsHolding(s, kind, id)
  if (hostIds.length === 0) return null
  return ownerOf(kind, hostIds, spaceOfHeld(s, kind, entityKey(hostIds[0] ?? '', id)))
}

function resolveWorkspaceHost(wsId: string): Resolution {
  const held = wsId ? (heldOwner(WORKSPACE, wsId) ?? heldOwner('thread', wsId)) : null
  if (held) return held
  const scope = wsId ? getWorkspaceScope(wsId) : null
  if (!scope) return absentEntity('no scope is recorded for the workspace')
  const project = resolveProjectHost(scope.projectId)
  return HOST_ID in project ? project : unresolved(project.reason, scope.projectId)
}

function resolveChatHost(chatId: string): Resolution {
  const held = heldOwner('thread', chatId) ?? heldOwner('chat', chatId)
  if (held) return held
  const wsId = getWorkspaceIdOwnedByChat(chatId)
  if (wsId === null) return absentEntity('no workspace scope records this chat as its owner')
  return resolveWorkspaceHost(wsId)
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

const subscribeChatResolution = (onChange: () => void) =>
  subscribeHostResolution(undefined, onChange)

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

export function subscribeHostResolution(
  wsId: string | undefined,
  onChange: () => void,
): () => void {
  const sources = hostSources()
  const stops = [
    sources.subscribeHosts(onChange),
    entityStore.subscribe(onChange),
    sources.subscribeStatuses(onChange),
  ]
  if (wsId !== undefined) stops.push(subscribeToWorkspaceScope(wsId, onChange))
  return () => stops.forEach((stop) => stop())
}

function useResolutionSubscription(key: HostKey) {
  const wsId = key.wsId
  return useCallback((onChange: () => void) => subscribeHostResolution(wsId, onChange), [wsId])
}

export function useResolvedHost(key: HostKey): string | null {
  return useSyncExternalStore(useResolutionSubscription(key), () => resolvedHostOf(key))
}

export function useWorkspaceIsLocal(wsId: string): boolean {
  return useResolvedHost({ wsId }) === LOCAL_HOST_ID
}

export function useHostResolved(key: HostKey): boolean {
  return useResolvedHost(key) !== null
}

export function unplacedProject(key: HostKey): string | null {
  if (!loaded() || isHostResolved(key)) return null
  return (key.wsId !== undefined ? getWorkspaceScope(key.wsId)?.projectId : key.projectId) ?? null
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
