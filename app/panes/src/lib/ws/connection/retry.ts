import type { StreamCallback } from '../waiter/stream-callback'
import type { Waiter } from '../waiter/waiter'

export interface Retry {
  callbacks: Set<StreamCallback>
  waiters: Waiter[]
  reconnectDelay: number
}
