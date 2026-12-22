import { vi } from 'vitest'

export const tauriInstances: MockTauriWebSocket[] = []
export class MockTauriWebSocket {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSED = 3
  onmessage: ((e: { data: string }) => void) | null = null
  onclose: (() => void) | null = null
  onopen: (() => void) | null = null
  onerror: ((e: unknown) => void) | null = null
  readyState = MockTauriWebSocket.OPEN
  send = vi.fn()
  close = vi.fn()
  constructor(
    public path: string,
    public options?: { hostId?: string },
  ) {
    tauriInstances.push(this)
  }
}
