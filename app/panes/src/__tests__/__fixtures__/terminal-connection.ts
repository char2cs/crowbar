import { vi } from 'vitest'

export type Frame = { data: Uint8Array; snapshot: boolean } | { exit: true; code: number }
type Size = { cols: number; rows: number }
type FrameListener = (frame: Frame) => void

const encoder = new TextEncoder()
const decoder = new TextDecoder()

export const asText = (data: string | Uint8Array) =>
  typeof data === 'string' ? data : decoder.decode(data)

export class FakeConnection {
  alive = true
  written: string[] = []
  private listener: FrameListener | null = null

  write = vi.fn((data: string) => this.written.push(data))
  resize = vi.fn()
  setTheme = vi.fn()
  close = vi.fn()
  onDrop = vi.fn(() => () => {})
  listen = vi.fn((cb: FrameListener) => {
    this.listener = cb
    return () => this.release(cb)
  })

  private release(cb: FrameListener) {
    if (this.listener === cb) this.listener = null
  }

  deliver(data: string) {
    this.listener?.({ data: encoder.encode(data), snapshot: false })
  }

  deliverSnapshot(data: string) {
    this.listener?.({ data: encoder.encode(data), snapshot: true })
  }

  exit(code: number) {
    this.listener?.({ exit: true, code })
  }
}

const disposable = () => ({ dispose: () => {} })

export class FakeTerminal {
  rows = 40
  order: string[] = []
  element = { parentElement: { addEventListener: vi.fn(), removeEventListener: vi.fn() } }
  buffer = { active: { type: 'normal' } }
  modes = { mouseTrackingMode: 'none', sendFocusMode: false }
  options: { theme?: unknown } = {}
  private resizeCb: ((size: Size) => void) | null = null
  private dataCb: ((data: string) => void) | null = null

  scrollToBottom = vi.fn()
  refresh = vi.fn()
  reset = vi.fn(() => this.order.push('reset'))
  write = vi.fn((data: string | Uint8Array, cb?: () => void) => {
    this.order.push(`write:${asText(data)}`)
    cb?.()
  })
  onData = vi.fn((cb: (data: string) => void) => {
    this.dataCb = cb
    return disposable()
  })
  onResize = vi.fn((cb: (size: Size) => void) => {
    this.resizeCb = cb
    return disposable()
  })
  onTitleChange = vi.fn(disposable)

  fireResize(size: Size) {
    this.resizeCb?.(size)
  }

  type(data: string) {
    this.dataCb?.(data)
  }
}
