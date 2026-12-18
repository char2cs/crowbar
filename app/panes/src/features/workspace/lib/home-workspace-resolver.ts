import { useSyncExternalStore } from 'react'
import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import type { HomeWorkspaceState } from '@/features/workspace/types/home-workspace-state'

const UNRESOLVED: HomeWorkspaceState = {
  wsId: null,
  owningChatId: null,
  localPath: null,
  error: false,
}
const MISSING: HomeWorkspaceState = { ...UNRESOLVED, error: true }

type WorkspaceRecords = EntityState['byKind']['workspace']
type WorkspaceData = WorkspaceRecords[string]['data']

const homesByWorkspaces = new WeakMap<object, ReadonlyMap<string, HomeWorkspaceState>>()

function homeOf(ws: WorkspaceData): HomeWorkspaceState {
  return {
    wsId: ws.id,
    owningChatId: ws.owningChatId || null,
    localPath: ws.localPath || null,
    error: false,
  }
}

function indexHomes(workspaces: WorkspaceRecords) {
  const homes = new Map<string, HomeWorkspaceState>()
  for (const { data: ws } of Object.values(workspaces)) {
    if (!ws.repoId && ws.projectId) homes.set(ws.projectId, homeOf(ws))
  }
  return homes
}

function homesOf(s: EntityState): ReadonlyMap<string, HomeWorkspaceState> {
  const workspaces = s.byKind.workspace
  const cached = homesByWorkspaces.get(workspaces)
  if (cached) return cached
  const homes = indexHomes(workspaces)
  homesByWorkspaces.set(workspaces, homes)
  return homes
}

function stateOf(s: EntityState, projectId: string | null): HomeWorkspaceState {
  if (!projectId) return UNRESOLVED
  const home = homesOf(s).get(projectId)
  if (home) return home
  return s.loaded.projects && projectId in s.byKind.project ? MISSING : UNRESOLVED
}

const read = (projectId: string) => stateOf(entityStore.getState(), projectId)

export function getKnownHomeWorkspaceIds(): string[] {
  return [...homesOf(entityStore.getState()).values()].flatMap((h) => (h.wsId ? [h.wsId] : []))
}

export function getHomeWorkspaceId(projectId: string): string | null {
  return read(projectId).wsId
}

export function useHomeWorkspaceState(projectId: string | null): HomeWorkspaceState {
  return useSyncExternalStore(entityStore.subscribe, () =>
    stateOf(entityStore.getState(), projectId),
  )
}
