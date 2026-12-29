import { listGlobalProviders } from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  isLatestProviderWrite,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'

function reportUnrefreshed(seq: number, failureHint: string, hostId: string): void {
  if (hostId === LOCAL_HOST.id && isLatestProviderWrite(seq))
    useAgentProvidersStore.getState().markUnavailable()
  toast.error('Could not refresh agents', failureHint)
}

function publishRead(seq: number, hostId: string, resolved: AgentProvider[]): void {
  if (isLatestProviderWrite(seq)) {
    useAgentProvidersStore.getState().setHostProviders(hostId, resolved)
  }
}

export async function refreshProviders(seq: number, failureHint: string, hostId = LOCAL_HOST.id) {
  const read = hostId === LOCAL_HOST.id ? listGlobalProviders() : listGlobalProviders(hostId)
  await read.then(
    (resolved) => publishRead(seq, hostId, resolved),
    () => reportUnrefreshed(seq, failureHint, hostId),
  )
}
