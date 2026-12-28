import { listGlobalProviders } from '@/features/agent/api/provider/agent-providers-api'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  isLatestProviderWrite,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'

export async function refreshProviders(seq: number, failureHint: string, hostId = LOCAL_HOST.id) {
  const local = hostId === LOCAL_HOST.id
  try {
    const resolved = await (local ? listGlobalProviders() : listGlobalProviders(hostId))
    if (isLatestProviderWrite(seq)) {
      useAgentProvidersStore.getState().setHostProviders(hostId, resolved)
    }
  } catch {
    if (local && isLatestProviderWrite(seq)) useAgentProvidersStore.getState().markUnavailable()
    toast.error('Could not refresh agents', failureHint)
  }
}
