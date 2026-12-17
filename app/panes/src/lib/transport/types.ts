interface BridgeHandler<T> {
  (payload: T): void
}

interface BridgeUnsubscribe {
  (): void
}

interface CrowbarBridge {
  mode: 'local' | 'remote'
  endpoint: string
  on<T = unknown>(event: string, handler: BridgeHandler<T>): BridgeUnsubscribe
  emit(event: string, payload?: unknown): void
}

declare global {
  interface Window {
    __CROWBAR__: CrowbarBridge
  }
}

export type {}
