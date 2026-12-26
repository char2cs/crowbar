import { vi } from 'vitest'

const DEFAULT_LIVE = ['pty-1', 'pty-A', 'pty-B', 'pty-C']

export class FakeConn {
  alive = true
  readonly close = vi.fn(() => {
    this.alive = false
  })
  private readonly drops: Array<() => void> = []

  constructor(
    readonly sessionId: string,
    readonly base: string,
  ) {}

  drop = () => {
    this.alive = false
    this.drops.forEach((cb) => cb())
  }

  onDrop = (cb: () => void) => {
    this.drops.push(cb)
    return () => {}
  }
}

class TerminalBridge {
  opened: FakeConn[] = []
  live: string[] = [...DEFAULT_LIVE]
  listCalls: string[] = []
  listGate: Promise<void> | null = null
  createGate: Promise<void> | null = null
  createGates: Promise<void>[] = []
  failList = false
  listError: unknown = null
  refuseOpen = false
  createError: unknown = null
  created = 0

  reset() {
    Object.assign(this, new TerminalBridge())
  }

  failCreate(fail: unknown) {
    if (fail === 'open') this.refuseOpen = true
    else this.createError = fail
  }
}

export const bridge = new TerminalBridge()

export function openTerminal(sessionId: string, base: string): FakeConn {
  if (bridge.refuseOpen) throw new Error('remote hosts need the desktop app')
  const conn = new FakeConn(sessionId, base)
  bridge.opened.push(conn)
  return conn
}

async function failedList(): Promise<never> {
  bridge.failList = false
  throw bridge.listError ?? new Error('daemon unreachable')
}

export async function terminalListLive(base: string): Promise<string[]> {
  bridge.listCalls.push(base)
  if (bridge.failList) return failedList()
  if (bridge.listGate) await bridge.listGate
  return [...bridge.live]
}

export async function terminalCreate(): Promise<string> {
  if (bridge.createError) throw bridge.createError
  const id = `fresh-${++bridge.created}`
  const gate = bridge.createGates.shift() ?? bridge.createGate
  if (gate) await gate
  return id
}
