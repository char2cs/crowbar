import { parseLogFrame } from '../record/frames'
import type { LogSocket } from './log-socket'
import type { LogStreamDeps } from './log-stream-deps'
import { LOG_STATE } from './log-stream-state'

const CONSOLE_LOGS_PATH = '/v1/console/logs'

const RECONNECT_BASE_MS = 1000
const RECONNECT_MAX_MS = 30_000

export interface LogStream {
  start(): void
  stop(): void
  running(): boolean
}

function streamPath(cursor: number | null): string {
  const query = new URLSearchParams({ level: 'debug' })
  if (cursor !== null) query.set('since', String(cursor))
  return `${CONSOLE_LOGS_PATH}?${query.toString()}`
}

class ReconnectingLogStream implements LogStream {
  private active = false
  private socket: LogSocket | null = null
  private generation = 0
  private delay = RECONNECT_BASE_MS
  private timer: unknown = null
  private retrying = false

  constructor(private readonly deps: LogStreamDeps) {}

  start(): void {
    if (this.active) return
    this.active = true
    this.retrying = false
    this.delay = RECONNECT_BASE_MS
    this.connect()
  }

  stop(): void {
    if (!this.active) return
    this.active = false
    this.release()
    this.deps.onState(LOG_STATE.idle)
  }

  running(): boolean {
    return this.active
  }

  private release(): void {
    this.generation++
    if (this.timer !== null) this.deps.timers.clear(this.timer)
    this.timer = null
    const current = this.socket
    this.socket = null
    if (!current) return
    current.onopen = current.onmessage = current.onclose = current.onerror = null
    current.close()
  }

  private connect(): void {
    const mine = ++this.generation
    this.deps.onState(this.retrying ? LOG_STATE.reconnecting : LOG_STATE.connecting)
    const next = this.deps.open(streamPath(this.deps.cursor()))
    this.socket = next
    next.onopen = () => this.opened(mine)
    next.onmessage = ({ data }) => this.received(mine, data)
    next.onclose = () => this.closed(mine)
    next.onerror = () => {}
  }

  private opened(mine: number): void {
    if (mine !== this.generation) return
    this.delay = RECONNECT_BASE_MS
    this.deps.onState(LOG_STATE.live)
  }

  private received(mine: number, data: string): void {
    if (mine !== this.generation) return
    this.deps.onFrame(parseLogFrame(data))
  }

  private closed(mine: number): void {
    if (mine !== this.generation || !this.active) return
    this.socket = null
    this.retrying = true
    this.deps.onState(LOG_STATE.reconnecting)
    const wait = this.delay
    this.delay = Math.min(this.delay * 2, RECONNECT_MAX_MS)
    this.timer = this.deps.timers.set(() => this.reconnect(), wait)
  }

  private reconnect(): void {
    this.timer = null
    if (this.active) this.connect()
  }
}

export function createLogStream(deps: LogStreamDeps): LogStream {
  return new ReconnectingLogStream(deps)
}
