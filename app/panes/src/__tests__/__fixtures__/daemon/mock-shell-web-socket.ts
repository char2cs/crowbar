import { vi } from 'vitest'

export const shellSockets: MockShellWebSocket[] = []
export class MockShellWebSocket {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSED = 3
  onmessage: ((e: { data: string }) => void) | null = null
  onclose: (() => void) | null = null
  onopen: (() => void) | null = null
  onerror: ((e: unknown) => void) | null = null
  readyState = MockShellWebSocket.OPEN
  binaryType: BinaryType = 'blob'
  send = vi.fn()
  close = vi.fn()
  constructor(
    public path: string,
    public hostId: string,
  ) {
    shellSockets.push(this)
  }
}
