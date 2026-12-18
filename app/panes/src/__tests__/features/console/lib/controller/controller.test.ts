import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createConsoleController } from '@/features/console/lib/controller/controller'
import type { LogSocket } from '@/features/console/lib/stream/log-socket'
import { useConsoleStore } from '@/features/console/stores/console-store'

class FakeSocket implements LogSocket {
  onopen: (() => void) | null = null
  onmessage: ((event: { data: string }) => void) | null = null
  onclose: (() => void) | null = null
  onerror: ((event: unknown) => void) | null = null
  closed = false
  constructor(readonly path: string) {}
  close() {
    this.closed = true
  }
  send(frame: object) {
    this.onmessage?.({ data: JSON.stringify(frame) })
  }
}

const FLUSH_MS = 50
const RECONNECT_MS = 1000
const PATH = '/v1/console/logs?level=debug'
const log = (seq: number) => ({ type: 'log', seq, time: '', level: 'info', msg: `m${seq}` })
const ready = (seq: number) => ({ type: 'ready', seq })
const resetReady = (seq: number) => ({ type: 'ready', seq, reset: true })

describe('console', () => {
  let sockets: FakeSocket[]
  let controller: ReturnType<typeof createConsoleController>
  const last = () => sockets[sockets.length - 1]
  const shown = () =>
    useConsoleStore.getState().entries.map((e) => (e.kind === 'log' ? e.record.msg : e.kind))
  const openConsole = () => useConsoleStore.getState().setOpen(true)

  function openSocket(path: string): FakeSocket {
    const socket = new FakeSocket(path)
    sockets.push(socket)
    return socket
  }

  const timers = {
    set: (fn: () => void, ms: number) => setTimeout(fn, ms),
    clear: (handle: unknown) => clearTimeout(handle as ReturnType<typeof setTimeout>),
  }

  beforeEach(() => {
    vi.useFakeTimers()
    useConsoleStore.setState(useConsoleStore.getInitialState())
    sockets = []
    controller = createConsoleController({ store: useConsoleStore, open: openSocket, timers })
  })

  afterEach(() => {
    controller.dispose()
    vi.useRealTimers()
  })

  describe('console controller', () => {
    it('opens no socket until the console is opened, and closes it when it is closed', () => {
      expect(sockets).toHaveLength(0)
      openConsole()
      expect(sockets).toHaveLength(1)
      expect(last().path).toBe(PATH)
      useConsoleStore.getState().setOpen(false)
      expect(last().closed).toBe(true)
      expect(useConsoleStore.getState().stream).toBe('idle')
    })

    it('shows nothing of a replay until its ready, then folds it in as a batch', () => {
      openConsole()
      last().send(log(1))
      last().send(log(2))
      vi.advanceTimersByTime(FLUSH_MS * 2)
      expect(shown()).toEqual([])
      last().send(ready(2))
      vi.advanceTimersByTime(FLUSH_MS)
      expect(shown()).toEqual(['m1', 'm2'])
    })

    it.each([
      ['passes live frames after ready through on the next flush', [ready(0), log(1)]],
      ['holds frames that arrive before onopen as part of the replay', [log(1), ready(1)]],
    ])('%s', (_case, frames) => {
      openConsole()
      frames.forEach((frame) => last().send(frame))
      vi.advanceTimersByTime(FLUSH_MS)
      expect(shown()).toEqual(['m1'])
    })

    it('goes live when the socket opens', () => {
      openConsole()
      last().onopen?.()
      expect(useConsoleStore.getState().stream).toBe('live')
    })

    it('reconnects from the cursor, and a reset replay replaces what was shown', () => {
      openConsole()
      last().send(log(1))
      last().send(log(2))
      last().send(ready(2))
      vi.advanceTimersByTime(FLUSH_MS)

      last().onclose?.()
      expect(useConsoleStore.getState().stream).toBe('reconnecting')
      vi.advanceTimersByTime(RECONNECT_MS)
      expect(sockets).toHaveLength(2)
      expect(last().path).toBe(`${PATH}&since=2`)

      last().send(log(1))
      last().send(resetReady(1))
      vi.advanceTimersByTime(FLUSH_MS)
      expect(shown()).toEqual(['restarted', 'm1'])
    })

    it('resumes from the cursor when the console is closed and reopened', () => {
      openConsole()
      last().send(ready(0))
      last().send(log(5))
      useConsoleStore.getState().setOpen(false)
      openConsole()
      expect(last().path).toBe(`${PATH}&since=5`)
    })
  })
})
