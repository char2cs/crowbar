import { splitHostPath } from '@/lib/host/host-path'

import { bindSocket } from '../channel/channel-handlers'
import type { Channel } from '../channel/channel'
import type { ChannelContext } from '../channel/channel-context'
import { reportChannelClosed } from '../connection/connection-store'
import { createTransport } from '../socket/create-transport'
import { BASE_RECONNECT_DELAY_MS } from '../connection/reconnect-backoff'
import type { Retry } from '../connection/retry'
import { refuseWaiters } from './refuse-waiters'
import type { WsLike } from '../socket/ws-like'

function newChannel(
  endpoint: string,
  hostId: string,
  socket: WsLike | null,
  retry?: Retry,
): Channel {
  return {
    socket,
    callbacks: retry?.callbacks ?? new Set(),
    waiters: retry?.waiters ?? [],
    opened: false,
    reconnectDelay: retry?.reconnectDelay ?? BASE_RECONNECT_DELAY_MS,
    endpoint,
    hostId,
    outbox: [],
  }
}

function park(ctx: ChannelContext, endpoint: string, hostId: string, retry?: Retry): Channel {
  const ch = newChannel(endpoint, hostId, null, retry)
  ctx.channels.set(endpoint, ch)
  reportChannelClosed(endpoint, hostId)
  ctx.parked.watch(hostId)
  if (ctx.ports.isHostLost(hostId)) refuseWaiters(ch.waiters, endpoint, 'its host is lost')
  return ch
}

function hangUp(ctx: ChannelContext, hostId: string): void {
  for (const ch of ctx.channels.values()) {
    const { socket } = ch
    const isLiveOnHost =
      ch.hostId === hostId && socket !== null && socket.readyState <= WebSocket.OPEN
    if (!isLiveOnHost) continue
    ch.outbox.splice(0)
    socket.close()
  }
}

function watchOutdated(ctx: ChannelContext, hostId: string): void {
  if (ctx.ports.isLocalHost(hostId) || ctx.outdated.has(hostId)) return
  ctx.outdated.set(
    hostId,
    ctx.ports.onHostOutdated(hostId, () => hangUp(ctx, hostId)),
  )
}

export function retryOf(ch: Channel, reconnectDelay: number): Retry {
  return { callbacks: ch.callbacks, waiters: ch.waiters.splice(0), reconnectDelay }
}

export function openChannel(ctx: ChannelContext, endpoint: string, retry?: Retry): Channel {
  const { hostId } = splitHostPath(endpoint)
  if (!ctx.ports.mayDial(hostId)) return park(ctx, endpoint, hostId, retry)
  watchOutdated(ctx, hostId)
  const socket = createTransport(endpoint)
  const ch = newChannel(endpoint, hostId, socket, retry)
  bindSocket(ch, socket, ctx, retry)
  ctx.channels.set(endpoint, ch)
  return ch
}
