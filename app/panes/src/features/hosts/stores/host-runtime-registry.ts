import { create } from 'zustand'
import type { HostRuntimeState } from '@/features/hosts/types/runtime/host-runtime-state'
import type { HostRuntimeStore } from '@/features/hosts/types/runtime/host-runtime-store'

function createHostRuntimeStore(): HostRuntimeStore {
  return create<HostRuntimeState>((set) => ({
    status: 'unknown',
    setStatus: (status) => set({ status }),
  }))
}

const registry = new Map<string, HostRuntimeStore>()

const listeners = new Set<() => void>()
function notify(): void {
  for (const listener of listeners) listener()
}

function subscribeHostRuntimeRegistry(callback: () => void): () => void {
  listeners.add(callback)
  return () => {
    listeners.delete(callback)
  }
}

export function getOrCreateHostRuntime(hostId: string): HostRuntimeStore {
  const existing = registry.get(hostId)
  if (existing) return existing
  const created = createHostRuntimeStore()
  registry.set(hostId, created)
  notify()
  return created
}

export function getHostRuntime(hostId: string): HostRuntimeStore | undefined {
  return registry.get(hostId)
}

export function destroyHostRuntime(hostId: string): void {
  if (registry.delete(hostId)) notify()
}

export function subscribeHostStatus(hostId: string, onChange: () => void): () => void {
  let watched = getHostRuntime(hostId)
  let unsubscribe = watched?.subscribe(onChange)
  const stopRegistry = subscribeHostRuntimeRegistry(() => {
    if (getHostRuntime(hostId) === watched) return
    unsubscribe?.()
    watched = getHostRuntime(hostId)
    unsubscribe = watched?.subscribe(onChange)
    onChange()
  })
  return () => {
    stopRegistry()
    unsubscribe?.()
  }
}

function dropDeadStores(watched: Map<HostRuntimeStore, () => void>, live: Set<HostRuntimeStore>) {
  for (const [store, unsubscribe] of watched) {
    if (live.has(store)) continue
    unsubscribe()
    watched.delete(store)
  }
}

function followLiveStores(watched: Map<HostRuntimeStore, () => void>, onChange: () => void) {
  const live = new Set(registry.values())
  dropDeadStores(watched, live)
  for (const store of live) if (!watched.has(store)) watched.set(store, store.subscribe(onChange))
}

export function subscribeHostStatuses(onChange: () => void): () => void {
  const watched = new Map<HostRuntimeStore, () => void>()
  followLiveStores(watched, onChange)
  const stopRegistry = subscribeHostRuntimeRegistry(() => {
    followLiveStores(watched, onChange)
    onChange()
  })
  return () => {
    stopRegistry()
    for (const unsubscribe of watched.values()) unsubscribe()
  }
}
