import { onHostOutdated } from '@/lib/host/host-greeting'
import type { WsHostPorts } from '@/lib/ws/daemon/ws-host-ports'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { getHostRuntime, subscribeHostStatus } from '@/features/hosts/host-runtime-registry'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'
import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'

const LOST: HostStatus[] = ['down', 'needs-repair', 'update-required']

function mayDial(hostId: string): boolean {
  if (hostId === LOCAL_HOST.id) return true
  if (!useHostConfigStore.getState().hosts.some((host) => host.id === hostId)) return false
  return getHostRuntime(hostId)?.getState().status === 'up'
}

function isHostLost(hostId: string): boolean {
  const status = getHostRuntime(hostId)?.getState().status
  return status !== undefined && LOST.includes(status)
}

function onHostLost(hostId: string, listener: () => void): () => void {
  return subscribeHostStatus(hostId, () => {
    if (isHostLost(hostId)) listener()
  })
}

function onHostReady(hostId: string, listener: () => void): () => void {
  return subscribeHostStatus(hostId, () => {
    if (mayDial(hostId)) listener()
  })
}

export const hostPorts: WsHostPorts = {
  isLocalHost: (hostId) => hostId === LOCAL_HOST.id,
  mayDial,
  hasLocalDaemon,
  onHostReady,
  isHostLost,
  onHostLost,
  onHostOutdated,
}
