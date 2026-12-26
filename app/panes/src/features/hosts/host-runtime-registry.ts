import { create, createStore } from 'zustand'
import type { HostRuntimeState } from '@/features/hosts/types/runtime/host-runtime-state'
import type { HostRuntimeStore } from '@/features/hosts/types/runtime/host-runtime-store'

function createHostRuntimeStore(): HostRuntimeStore {
  return create<HostRuntimeState>((set) => ({
    status: 'unknown',
    setStatus: (status) => set({ status }),
  }))
}

const registry = createStore<{ runtimes: Readonly<Record<string, HostRuntimeStore>> }>()(() => ({
  runtimes: {},
}))

export function getOrCreateHostRuntime(hostId: string): HostRuntimeStore {
  const existing = getHostRuntime(hostId)
  if (existing) return existing
  const created = createHostRuntimeStore()
  registry.setState((s) => ({ runtimes: { ...s.runtimes, [hostId]: created } }))
  return created
}

export function getHostRuntime(hostId: string): HostRuntimeStore | undefined {
  return registry.getState().runtimes[hostId]
}

export function destroyHostRuntime(hostId: string): void {
  if (!getHostRuntime(hostId)) return
  registry.setState((s) => {
    const runtimes = { ...s.runtimes }
    delete runtimes[hostId]
    return { runtimes }
  })
}

export function subscribeHostStatus(hostId: string, onChange: () => void): () => void {
  let watched = getHostRuntime(hostId)
  let unsubscribe = watched?.subscribe(onChange)
  const stopRegistry = registry.subscribe(() => {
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
  const live = new Set(Object.values(registry.getState().runtimes))
  dropDeadStores(watched, live)
  for (const store of live) if (!watched.has(store)) watched.set(store, store.subscribe(onChange))
}

export function subscribeHostStatuses(onChange: () => void): () => void {
  const watched = new Map<HostRuntimeStore, () => void>()
  followLiveStores(watched, onChange)
  const stopRegistry = registry.subscribe(() => {
    followLiveStores(watched, onChange)
    onChange()
  })
  return () => {
    stopRegistry()
    for (const unsubscribe of watched.values()) unsubscribe()
  }
}
