import type { Frame } from '@/core/stream/frame/frame'

export interface ScopeKindHandler {
  since?(hostId: string, key: string): number
  bytes?(hostId: string, key: string): number
  subscribed?(hostId: string, scope: string): void
  frame(hostId: string, f: Frame): void
  epoch?(hostId: string, epoch: string): void
  forget?(hostId: string): void
}
