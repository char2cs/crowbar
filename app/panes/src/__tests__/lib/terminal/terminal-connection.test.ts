import { describe, expect, it, vi } from 'vitest'

import { TerminalConnection } from '@/lib/terminal/terminal-connection'
import { TerminalConnectionState } from '@/lib/terminal/terminal-connection-state'
import type { TerminalFrame } from '@/lib/terminal/terminal-frame'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'

class FakeSocket {
  onopen: (() => void) | null = null
  onmessage: ((e: { data: string | ArrayBuffer }) => void) | null = null
  onclose: (() => void) | null = null
  sent: string[] = []
  close = vi.fn()

  send(data: string) {
    this.sent.push(data)
  }

  open() {
    this.onopen?.()
  }

  output(tag: number, text: string) {
    const bytes = new TextEncoder().encode(text)
    const buf = new Uint8Array(bytes.length + 1)
    buf[0] = tag
    buf.set(bytes, 1)
    this.onmessage?.({ data: buf.buffer })
  }

  exit(code: number) {
    this.onmessage?.({ data: JSON.stringify({ type: 'exit', code }) })
  }

  drop() {
    this.onclose?.()
  }
}

const text = (frame: TerminalFrame) =>
  frame.exit ? `exit:${frame.code}` : new TextDecoder().decode(frame.data)

function attach() {
  const socket = new FakeSocket()
  const conn = new TerminalConnection('s1', '/x', socket)
  const frames: TerminalFrame[] = []
  const drop = vi.fn()
  conn.onDrop(drop)
  return { socket, conn, frames, drop }
}

type Harness = ReturnType<typeof attach>

interface Scenario {
  name: string
  act: (h: Harness) => void
  observe: (h: Harness) => unknown
  expected: unknown
}

const SCENARIOS: Scenario[] = [
  {
    name: 'delivers the exit frame in order and does not report the following close as a drop',
    act: ({ socket }) => {
      socket.open()
      socket.output(0, 'bye')
      socket.exit(3)
      socket.drop()
    },
    observe: ({ frames, drop, conn }) => ({
      frames: frames.map(text),
      drops: drop.mock.calls.length,
      state: conn.state,
      alive: conn.alive,
    }),
    expected: {
      frames: ['bye', 'exit:3'],
      drops: 0,
      state: TerminalConnectionState.Exited,
      alive: false,
    },
  },
  {
    name: 'a close with no exit frame is a transport drop, reported once',
    act: ({ socket }) => {
      socket.open()
      socket.drop()
      socket.drop()
    },
    observe: ({ drop, conn }) => ({ drops: drop.mock.calls.length, state: conn.state }),
    expected: { drops: 1, state: TerminalConnectionState.Dropped },
  },
  {
    name: 'queues input sent before the socket opens and flushes it in order; a theme coalesces',
    act: ({ socket, conn }) => {
      conn.write('a')
      conn.resize(40, 120)
      conn.setTheme({ background: '#000', foreground: '#fff', dark: true })
      conn.setTheme({ background: '#fff', foreground: '#000', dark: false })
      conn.write('b')
      socket.open()
    },
    observe: ({ socket }) => socket.sent.map((sent) => JSON.parse(sent)),
    expected: [
      { data: 'a' },
      { type: 'resize', cols: 120, rows: 40 },
      { data: 'b' },
      { type: 'theme', bg: '#fff', fg: '#000', dark: false },
    ],
  },
  {
    name: 'close() detaches: the socket closes, nothing is reported, later frames are ignored',
    act: ({ socket, conn }) => {
      socket.open()
      conn.close()
      socket.drop()
      socket.output(0, 'late')
      conn.write('ignored')
    },
    observe: ({ socket, drop, frames }) => ({
      closed: socket.close.mock.calls.length,
      drops: drop.mock.calls.length,
      frames,
      sent: socket.sent,
    }),
    expected: { closed: 1, drops: 0, frames: [], sent: [] },
  },
]

describe('TerminalConnection', () => {
  it.each(SCENARIOS)('$name', ({ act, observe, expected }) => {
    const harness = attach()
    harness.conn.listen((frame) => harness.frames.push(frame))
    act(harness)
    expect(observe(harness)).toEqual(expected)
  })

  it('decodes binary output and snapshot frames, holding them for the first listener', () => {
    const { socket, conn } = attach()
    socket.open()
    socket.output(1, 'REDRAW')
    socket.output(0, 'tail ✓')

    const frames: TerminalFrame[] = []
    conn.listen((f) => frames.push(f))
    expect(frames.map(text)).toEqual(['REDRAW', 'tail ✓'])
    expect(frames.map((f) => !f.exit && f.snapshot)).toEqual([true, false])
  })
})

describe('TerminalConnection to a remote host', () => {
  it('closes its socket when the host comes to need an update', () => {
    const set = getOrCreateHostRuntime('box').getState().setStatus
    const socket = new FakeSocket()
    new TerminalConnection('s1', 'crowbar://box/v1/x', socket)
    set('up')
    expect(socket.close).not.toHaveBeenCalled()
    set('update-required')
    expect(socket.close).toHaveBeenCalledTimes(1)
    destroyHostRuntime('box')
  })
})
