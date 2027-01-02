import type { Channel } from '../channel/channel'
import { BASE_RECONNECT_DELAY_MS } from '../connection/reconnect-backoff'
import { refuseWaiters } from '../waiter/refuse-waiters'
import type { WsHostPorts } from './ws-host-ports'

export interface ParkedHosts {
  watch(hostId: string): void
  unwatchIfNoneParked(hostId: string): void
}

function isParkedOn(ch: Channel, hostId: string): boolean {
  return ch.socket === null && ch.hostId === hostId
}

export function createParkedHosts(
  channels: Map<string, Channel>,
  ports: WsHostPorts,
  reopen: (ch: Channel, reconnectDelay: number) => void,
): ParkedHosts {
  const watches = new Map<string, VoidFunction>()

  function unwatch(hostId: string): void {
    watches.get(hostId)?.()
    watches.delete(hostId)
  }

  const parkedOn = (hostId: string) => [...channels.values()].filter((ch) => isParkedOn(ch, hostId))

  function reopenParked(hostId: string): void {
    unwatch(hostId)
    parkedOn(hostId).forEach((ch) => reopen(ch, BASE_RECONNECT_DELAY_MS))
  }

  function refuseParked(hostId: string): void {
    for (const ch of parkedOn(hostId)) refuseWaiters(ch.waiters, ch.endpoint, 'its host is lost')
  }

  function watch(hostId: string): void {
    if (watches.has(hostId)) return
    const stops = [
      ports.onHostReady(hostId, () => reopenParked(hostId)),
      ports.onHostLost(hostId, () => refuseParked(hostId)),
    ]
    watches.set(hostId, () => stops.forEach((stop) => stop()))
  }

  function unwatchIfNoneParked(hostId: string): void {
    if (parkedOn(hostId).length === 0) unwatch(hostId)
  }

  return { watch, unwatchIfNoneParked }
}
