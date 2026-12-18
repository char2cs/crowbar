import type { PaneClient } from '@/sdk/pane/pane-client'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'

function readHeldAgents(): void {
  const { status, remote, loadLocal, loadHost } = useAgentProvidersStore.getState()
  if (status !== 'idle') void loadLocal()
  Object.keys(remote).forEach((hostId) => void loadHost(hostId))
}

export function followShellAgents(client: Pick<PaneClient, 'onAgentsChanged'>): () => void {
  return client.onAgentsChanged(readHeldAgents)
}
