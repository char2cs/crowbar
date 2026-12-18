import { followStreamFailures } from '@/features/hosts/lib/failure/host-failures'
import { startHostProber } from '@/features/hosts/lib/probe/host-prober'
import type { ProbeScope } from '@/features/hosts/lib/probe/probe-scope'
import { getHostRuntime, subscribeHostStatus } from '@/features/hosts/stores/host-runtime-registry'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type HostStatus } from '@/features/hosts/types/runtime/host-status'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import type { ConnectionStatus } from '@/lib/ws/connection/connection-status'

export function startHostStatus(scope?: ProbeScope): () => void {
  const stopProber = startHostProber(scope)
  const stopFailures = followStreamFailures()
  return () => {
    stopProber()
    stopFailures()
  }
}

const LOCAL_STATUS: Record<ConnectionStatus, HostStatus> = {
  idle: 'unknown',
  connected: 'up',
  disconnected: 'down',
  migrating: 'down',
}

export function hostStatusOf(hostId: string): HostStatus {
  if (hostId === LOCAL_HOST.id) return LOCAL_STATUS[useConnectionStore.getState().status]
  return getHostRuntime(hostId)?.getState().status ?? 'unknown'
}

export function subscribeHostStatusOf(hostId: string, onChange: () => void): () => void {
  if (hostId === LOCAL_HOST.id) return useConnectionStore.subscribe(onChange)
  return subscribeHostStatus(hostId, onChange)
}

export function onHostUp(hostId: string, onUp: () => void): () => void {
  let was = hostStatusOf(hostId)
  return subscribeHostStatusOf(hostId, () => {
    const now = hostStatusOf(hostId)
    if (now === 'up' && was !== 'up') onUp()
    was = now
  })
}
