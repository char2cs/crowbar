import type { WorkspaceRegistryChange } from '@/features/workspace/types/workspace-registry-change'
import { createWorkspaceStore, type WorkspaceStore } from '../workspace-store'
import { loadFromLocalStorage } from '../workspace-persistence'

export class WorkspaceRegistry {
  private readonly stores = new Map<string, WorkspaceStore>()
  private readonly activeListeners = new Set<() => void>()
  private readonly registryListeners = new Set<(change: WorkspaceRegistryChange) => void>()
  private activeId: string | null = null
  private detached: WorkspaceStore | undefined

  setActiveId(wsId: string | null) {
    if (this.activeId === wsId) return
    this.activeId = wsId
    for (const listener of [...this.activeListeners]) listener()
  }

  getActiveId() {
    return this.activeId
  }

  subscribeActiveId(listener: () => void) {
    this.activeListeners.add(listener)
    return () => {
      this.activeListeners.delete(listener)
    }
  }

  get(wsId: string) {
    return this.stores.get(wsId)
  }

  getOrCreate(wsId: string) {
    const existing = this.stores.get(wsId)
    if (existing) return existing
    const store = createWorkspaceStore(wsId, loadFromLocalStorage(wsId) ?? undefined)
    this.stores.set(wsId, store)
    this.notify('registered')
    return store
  }

  detachedStore() {
    this.detached ??= createWorkspaceStore('')
    return this.detached
  }

  destroy(wsId: string) {
    this.stores.delete(wsId)
    this.notify('destroyed')
  }

  ids() {
    return Array.from(this.stores.keys())
  }

  subscribe(callback: (change: WorkspaceRegistryChange) => void) {
    this.registryListeners.add(callback)
    return () => {
      this.registryListeners.delete(callback)
    }
  }

  private notify(change: WorkspaceRegistryChange) {
    for (const listener of this.registryListeners) listener(change)
  }
}
