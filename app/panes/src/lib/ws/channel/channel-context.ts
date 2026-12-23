import type { Channel } from './channel'
import type { ParkedHosts } from '../daemon/parked-hosts'
import type { WsHostPorts } from '../daemon/ws-host-ports'

export interface ChannelContext {
  channels: Map<string, Channel>
  dropListeners: Map<string, Set<VoidFunction>>
  outdated: Map<string, VoidFunction>
  ports: WsHostPorts
  parked: ParkedHosts
  reopen(ch: Channel, reconnectDelay: number): void
}
