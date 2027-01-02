import type { ChannelContext } from './channel-context'
import { isWebSocketCapable } from '../socket/url'

export function openedOn(ctx: ChannelContext, endpoint: string): Promise<void> {
  const ch = ctx.channels.get(endpoint)
  if (!isWebSocketCapable() || !ch) {
    return Promise.reject(new Error(`${endpoint}: no socket can carry it`))
  }
  if (ch.socket?.readyState === WebSocket.OPEN) return Promise.resolve()
  if (ch.socket === null && ctx.ports.isHostLost(ch.hostId)) {
    return Promise.reject(new Error(`${endpoint}: its host is lost`))
  }
  return new Promise((resolve, reject) => ch.waiters.push({ resolve, reject }))
}
