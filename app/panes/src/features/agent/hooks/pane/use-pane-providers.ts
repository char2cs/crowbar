import { useEffect } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { watchScope } from '@/core/stream/stream'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'

function readCatalog(hostId: string): void {
  const store = useAgentProvidersStore.getState()
  void (hostId === LOCAL_HOST.id ? store.loadLocal() : store.loadHost(hostId))
}

export function usePaneProviders(hostId: string): AgentProvider[] {
  const providers = useAgentProvidersStore((s) => providersOf(s, hostId))
  useEffect(() => watchScope(hostId, 'projects', { synced: () => readCatalog(hostId) }), [hostId])
  return providers
}
