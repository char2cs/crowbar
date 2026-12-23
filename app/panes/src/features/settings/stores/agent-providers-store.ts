import { create } from 'zustand'
import type { StoreApi } from 'zustand'
import {
  listGlobalProviders,
  listProviders,
} from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { onHostRemoved, useHostConfigStore } from '@/features/hosts/host-config-store'
import { ProviderRequestSequence } from '@/features/settings/stores/provider-request-sequence'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { resolvedHostOf } from '@/lib/host/host-resolve'
import {
  STATUS_FAILED,
  STATUS_IDLE,
  STATUS_LOADING,
  STATUS_READY,
} from '@/features/settings/types/agent-providers-status'
import type { AgentProvidersStatus } from '@/features/settings/types/agent-providers-status'

interface AgentProvidersState {
  status: AgentProvidersStatus
  providers: AgentProvider[]
  remote: Record<string, AgentProvider[]>
  setProviders: (providers: AgentProvider[]) => void
  setHostProviders: (hostId: string, providers: AgentProvider[]) => void
  load: (wsId: string) => Promise<void>
  loadLocal: () => Promise<void>
  whenLocalRead: () => Promise<boolean>
  loadHost: (hostId: string) => Promise<AgentProvider[] | null>
  markUnavailable: () => void
}

type ProvidersStoreApi = Pick<StoreApi<AgentProvidersState>, 'setState' | 'getState'>

function watchSettledRead(
  store: StoreApi<AgentProvidersState>,
  resolve: (status: AgentProvidersStatus) => void,
): void {
  const stop = store.subscribe(({ status }) => {
    if (status !== STATUS_READY && status !== STATUS_FAILED) return
    stop()
    resolve(status)
  })
}

function whenLocalRead(store: StoreApi<AgentProvidersState>): Promise<boolean> {
  const { status, loadLocal } = store.getState()
  if (status === STATUS_READY) return Promise.resolve(true)
  const settled = new Promise<AgentProvidersStatus>((resolve) => watchSettledRead(store, resolve))
  if (status !== STATUS_LOADING) void loadLocal()
  return settled.then((read) => read === STATUS_READY)
}

const requests = new ProviderRequestSequence()

export const beginProviderWrite = (): number => requests.beginWrite()

export const isLatestProviderWrite = (seq: number): boolean => requests.isLatestWrite(seq)

async function readLocal(
  store: ProvidersStoreApi,
  fetchList: () => Promise<AgentProvider[]>,
): Promise<void> {
  const seq = requests.beginLoad()
  const writes = requests.currentWrite()
  if (store.getState().status !== STATUS_READY) store.setState({ status: STATUS_LOADING })
  try {
    const providers = await fetchList()
    if (!requests.isLatestLoad(seq)) return
    const supersededByWrite = !isLatestProviderWrite(writes)
    store.setState(
      supersededByWrite ? { status: STATUS_READY } : { providers, status: STATUS_READY },
    )
  } catch {
    if (!requests.isLatestLoad(seq)) return
    store.setState({ status: store.getState().providers.length > 0 ? STATUS_READY : STATUS_FAILED })
  }
}

async function loadHost(store: ProvidersStoreApi, hostId: string): Promise<AgentProvider[] | null> {
  try {
    const providers = await listGlobalProviders(hostId)
    store.getState().setHostProviders(hostId, providers)
    return providers
  } catch {
    return null
  }
}

function setHostProviders(store: ProvidersStoreApi, hostId: string, providers: AgentProvider[]) {
  if (hostId === LOCAL_HOST.id) {
    store.getState().setProviders(providers)
    return
  }
  const known = useHostConfigStore.getState().hosts.some((host) => host.id === hostId)
  if (known) store.setState((s) => ({ remote: { ...s.remote, [hostId]: providers } }))
}

function markUnavailable(store: ProvidersStoreApi): void {
  if (store.getState().providers.length > 0) return
  store.setState({ status: STATUS_FAILED })
}

async function loadWorkspace(store: ProvidersStoreApi, wsId: string): Promise<void> {
  const hostId = resolvedHostOf({ wsId })
  if (hostId === LOCAL_HOST.id) {
    await readLocal(store, () => listProviders(wsId))
    return
  }
  if (hostId !== null) await loadHost(store, hostId)
}

export const useAgentProvidersStore = create<AgentProvidersState>((set, get, api) => {
  const store: ProvidersStoreApi = { setState: set, getState: get }
  return {
    status: STATUS_IDLE,
    providers: [],
    remote: {},
    setProviders: (providers) => set({ providers, status: STATUS_READY }),
    setHostProviders: (hostId, providers) => setHostProviders(store, hostId, providers),
    load: (wsId) => loadWorkspace(store, wsId),
    loadLocal: () => readLocal(store, () => listGlobalProviders()),
    whenLocalRead: () => whenLocalRead(api),
    loadHost: (hostId) => loadHost(store, hostId),
    markUnavailable: () => markUnavailable(store),
  }
})

onHostRemoved((hostId) => {
  const { remote } = useAgentProvidersStore.getState()
  if (!(hostId in remote)) return
  useAgentProvidersStore.setState({
    remote: Object.fromEntries(Object.entries(remote).filter(([id]) => id !== hostId)),
  })
})

const NO_PROVIDERS: AgentProvider[] = []

export function providersOf(
  state: Pick<AgentProvidersState, 'providers' | 'remote'>,
  hostId: string | null,
): AgentProvider[] {
  if (hostId === null) return NO_PROVIDERS
  return hostId === LOCAL_HOST.id ? state.providers : (state.remote[hostId] ?? NO_PROVIDERS)
}
