import { WorkspaceRegistry } from './workspace-registry'
import type { WorkspaceStore } from '../workspace-store'
import type { WorkspaceRegistryChange } from '@/features/workspace/types/workspace-registry-change'

const registry = new WorkspaceRegistry()

export function setActiveWorkspaceId(wsId: string | null): void {
  registry.setActiveId(wsId)
}

export function subscribeActiveWorkspaceId(listener: () => void): () => void {
  return registry.subscribeActiveId(listener)
}

export function getActiveWorkspaceId(): string | null {
  return registry.getActiveId()
}

export function getWorkspaceStore(wsId: string): WorkspaceStore | undefined {
  return registry.get(wsId)
}

export function detachedWorkspaceStore(): WorkspaceStore {
  return registry.detachedStore()
}

export function getOrCreateWorkspaceStore(wsId: string): WorkspaceStore {
  return registry.getOrCreate(wsId)
}

export function subscribeWorkspaceRegistry(
  callback: (change: WorkspaceRegistryChange) => void,
): () => void {
  return registry.subscribe(callback)
}

export function destroyWorkspaceStore(wsId: string): void {
  registry.destroy(wsId)
}

export function getAllActiveWorkspaceIds(): string[] {
  return registry.ids()
}
