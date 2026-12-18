import { Channel, invoke } from '@tauri-apps/api/core'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

const WS_CLOSE_SENTINEL = '\u0000crowbar-ws-close'
const READY_STATE_CLOSED = 3

export class TauriWebSocket {
  static readonly CONNECTING = 0
  static readonly OPEN = 1
  static readonly CLOSED = READY_STATE_CLOSED

  onopen: (() => void) | null = null
  onmessage: ((event: { data: string | ArrayBuffer }) => void) | null = null
  onclose: (() => void) | null = null
  onerror: ((event: unknown) => void) | null = null

  readyState: number = TauriWebSocket.CONNECTING

  private readonly connId: string
  private closed = false
  private early: (string | ArrayBuffer)[] | null = []

  constructor(path: string, options?: { idleTimeoutMs?: number; hostId?: string }) {
    this.connId = crypto.randomUUID()
    const hostId = options?.hostId ?? LOCAL_HOST_ID

    const channel = new Channel<string | ArrayBuffer>()
    channel.onmessage = (frame) => this.receive(frame)

    void invoke('ws_open', {
      connId: this.connId,
      path,
      onMessage: channel,
      idleTimeoutMs: options?.idleTimeoutMs ?? null,
      hostId: hostId === LOCAL_HOST_ID ? undefined : hostId,
    }).then(
      () => this.opened(),
      (err: unknown) => this.failed(err),
    )
  }

  private receive(frame: string | ArrayBuffer): void {
    if (!this.early) return this.deliver(frame)
    this.early.push(frame)
  }

  private opened(): void {
    const early = this.early ?? []
    this.early = null
    if (this.closed) {
      void invoke('ws_close', { connId: this.connId })
      return
    }
    this.readyState = TauriWebSocket.OPEN
    this.onopen?.()
    early.forEach((frame) => this.deliver(frame))
  }

  private failed(err: unknown): void {
    this.early = null
    this.readyState = TauriWebSocket.CLOSED
    if (this.closed) return
    this.onerror?.(err)
    this.onclose?.()
  }

  private deliver(frame: string | ArrayBuffer): void {
    if (this.readyState !== TauriWebSocket.OPEN) return
    if (frame === WS_CLOSE_SENTINEL) {
      this.readyState = TauriWebSocket.CLOSED
      this.onclose?.()
      return
    }
    this.onmessage?.({ data: frame })
  }

  send(data: string): void {
    void invoke('ws_send', { connId: this.connId, data })
  }

  close(): void {
    const wasConnecting = this.readyState === TauriWebSocket.CONNECTING
    this.readyState = TauriWebSocket.CLOSED
    this.closed = true
    if (!wasConnecting) {
      void invoke('ws_close', { connId: this.connId })
    }
    this.onclose?.()
  }
}
