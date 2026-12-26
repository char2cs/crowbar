import { onHostOutdated } from '@/lib/host/host-greeting'
import { splitHostPath } from '@/lib/host/host-path'
import { decodeFrame, type TerminalFrame } from '@/lib/terminal/terminal-frame'
import { TerminalConnectionState as State } from '@/lib/terminal/terminal-connection-state'
import { openTerminalSocket, type TerminalSocket } from '@/lib/terminal/terminal-socket'

export class TerminalConnection {
  readonly sessionId: string
  private state_: State = State.Connecting
  private readonly socket: TerminalSocket
  private outbox: string[] = []
  private pendingTheme: string | null = null
  private backlog: TerminalFrame[] = []
  private readonly listeners = new Set<(frame: TerminalFrame) => void>()
  private readonly dropListeners = new Set<() => void>()
  private readonly unwatch: () => void

  constructor(sessionId: string, path: string, socket?: TerminalSocket) {
    this.sessionId = sessionId
    this.socket = socket ?? openTerminalSocket(path)
    this.socket.onopen = () => this.handleOpen()
    this.socket.onmessage = (event) => this.handleMessage(event.data)
    this.socket.onclose = () => this.handleClose()
    const { hostId } = splitHostPath(path)
    this.unwatch = onHostOutdated(hostId, () => this.socket.close())
  }

  get state(): State {
    return this.state_
  }

  get alive(): boolean {
    return this.state_ === State.Connecting || this.state_ === State.Open
  }

  listen(onFrame: (frame: TerminalFrame) => void): () => void {
    this.listeners.add(onFrame)
    const held = this.backlog
    this.backlog = []
    for (const frame of held) onFrame(frame)
    return () => this.listeners.delete(onFrame)
  }

  onDrop(cb: () => void): () => void {
    this.dropListeners.add(cb)
    return () => this.dropListeners.delete(cb)
  }

  write(data: string): void {
    this.send(JSON.stringify({ data }))
  }

  resize(rows: number, cols: number): void {
    this.send(JSON.stringify({ type: 'resize', cols, rows }))
  }

  setTheme(theme: { background: string; foreground: string; dark: boolean }): void {
    const frame = JSON.stringify({
      type: 'theme',
      bg: theme.background,
      fg: theme.foreground,
      dark: theme.dark,
    })
    if (this.state_ === State.Open) return this.socket.send(frame)
    if (this.state_ === State.Connecting) this.pendingTheme = frame
  }

  close(): void {
    if (this.state_ === State.Closed) return
    this.state_ = State.Closed
    this.unwatch()
    this.listeners.clear()
    this.dropListeners.clear()
    this.socket.close()
  }

  private handleOpen(): void {
    if (this.state_ !== State.Connecting) return
    this.state_ = State.Open
    for (const frame of this.outbox) this.socket.send(frame)
    this.outbox = []
    if (this.pendingTheme) this.socket.send(this.pendingTheme)
    this.pendingTheme = null
  }

  private handleMessage(raw: unknown): void {
    if (this.state_ === State.Closed) return
    const frame = decodeFrame(raw)
    if (!frame) return
    if (frame.exit) this.state_ = State.Exited
    if (this.listeners.size === 0) return void this.backlog.push(frame)
    for (const listener of this.listeners) listener(frame)
  }

  private handleClose(): void {
    if (!this.alive) return
    this.unwatch()
    this.state_ = State.Dropped
    for (const cb of this.dropListeners) cb()
  }

  private send(frame: string): void {
    if (this.state_ === State.Open) return this.socket.send(frame)
    if (this.state_ === State.Connecting) this.outbox.push(frame)
  }
}
