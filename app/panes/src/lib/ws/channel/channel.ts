import type { StreamCallback } from '../waiter/stream-callback'
import type { Waiter } from '../waiter/waiter'
import type { WsLike } from '../socket/ws-like'

export interface Channel {
  socket: WsLike | null
  callbacks: Set<StreamCallback>
  opened: boolean
  reconnectDelay: number
  endpoint: string
  hostId: string
  waiters: Waiter[]
  outbox: string[]
  failure?: unknown
}
