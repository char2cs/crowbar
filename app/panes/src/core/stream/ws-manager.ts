import { createWSManager } from '@/lib/ws/create-ws-manager'
import { hostPorts } from '@/core/stream/host-ports'

export const wsManager = createWSManager({
  isLocalHost: (hostId) => hostPorts().isLocalHost(hostId),
  mayDial: (hostId) => hostPorts().mayDial(hostId),
  hasLocalDaemon: () => hostPorts().hasLocalDaemon(),
  onHostReady: (hostId, listener) => hostPorts().onHostReady(hostId, listener),
  isHostLost: (hostId) => hostPorts().isHostLost(hostId),
  onHostLost: (hostId, listener) => hostPorts().onHostLost(hostId, listener),
  onHostOutdated: (hostId, listener) => hostPorts().onHostOutdated(hostId, listener),
})
