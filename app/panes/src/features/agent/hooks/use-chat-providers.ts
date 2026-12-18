import { useEffect } from 'react'
import { selectProjectsSynced, useSelect } from '@/core/entities/selection/select'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'

function loadProvidersOnce(wsId: string) {
  const providers = useAgentProvidersStore.getState()
  if (providers.status === 'idle') void providers.load(wsId)
}

export function useChatProviders(wsId: string): void {
  useEffect(() => loadProvidersOnce(wsId), [wsId])
}

export function useChatListReady(): boolean {
  return useSelect(selectProjectsSynced)
}
