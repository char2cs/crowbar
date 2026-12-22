import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { Terminal } from '@xterm/xterm'
import type { TerminalConnection } from '@/lib/terminal/terminal-connection'
import {
  asText,
  FakeConnection,
  FakeTerminal,
} from '@/__tests__/__fixtures__/terminal/terminal-connection'

const themeReg = vi.hoisted(() => ({ listener: null as (() => void) | null }))

function onThemeChange(fn: () => void) {
  themeReg.listener = fn
  return () => {
    themeReg.listener = null
  }
}

vi.mock('@/extensions/themes/theme-registry', () => ({ themeRegistry: { onThemeChange } }))

import { useTerminalConnection } from '@/features/terminal/hooks/attachment/use-terminal-connection'
import { required } from '@/__tests__/__fixtures__/required'

const RIS = '\x1bc'
type Overrides = Record<string, unknown>

describe('terminal connection', () => {
  let bridge = new FakeConnection()
  beforeEach(() => {
    bridge = new FakeConnection()
  })

  function connectionProps(terminal: unknown, overrides: Overrides) {
    return {
      connection: bridge as unknown as TerminalConnection,
      created: false,
      getTerminalTheme: () => ({}),
      sessionId: 'sess-1',
      terminal: terminal as Terminal,
      updateSession: () => {},
      ...overrides,
    }
  }

  function renderConnection(terminal: unknown, overrides: Overrides = {}) {
    return renderHook(() => useTerminalConnection(connectionProps(terminal, overrides)))
  }

  function renderConnectionRerenderable(terminal: unknown, initialOverrides: Overrides = {}) {
    return renderHook(
      (props: Overrides) => useTerminalConnection(connectionProps(terminal, props)),
      {
        initialProps: initialOverrides,
      },
    )
  }

  function reattachTo(rerender: (props: Overrides) => void) {
    bridge = new FakeConnection()
    rerender({ connection: bridge })
  }

  function rowZeroAcrossTasks(...steps: ((reattach: () => void) => void)[]) {
    vi.useFakeTimers()
    let now = 0
    vi.spyOn(performance, 'now').mockImplementation(() => (now += 13))
    const terminal = new Terminal({ cols: 20, rows: 4, allowProposedApi: true })
    const { rerender } = renderConnectionRerenderable(terminal, {})
    for (const step of steps) act(() => step(() => reattachTo(rerender)))
    const seen: string[] = []
    while (vi.getTimerCount() > 0) {
      act(() => void vi.advanceTimersToNextTimer())
      seen.push(required(terminal.buffer.active.getLine(0)).translateToString(true))
    }
    vi.useRealTimers()
    terminal.dispose()
    return seen
  }

  describe('useTerminalConnection — re-attach viewport finalize', () => {
    afterEach(() => {
      vi.restoreAllMocks()
    })

    it('repaints + scrolls to bottom once after the first post-attach flush', () => {
      const term = new FakeTerminal()
      renderConnection(term)

      act(() => bridge.deliver('REPLAYED SCROLLBACK'))

      expect(term.write).toHaveBeenCalledTimes(1)
      expect(asText(term.write.mock.calls[0][0])).toBe('REPLAYED SCROLLBACK')
      expect(term.scrollToBottom).toHaveBeenCalledTimes(1)
      expect(term.refresh).toHaveBeenCalledTimes(1)
      expect(term.refresh).toHaveBeenCalledWith(0, 39)
    })

    it('does NOT re-run the expensive finalize on subsequent live output', () => {
      const term = new FakeTerminal()
      renderConnection(term)

      act(() => bridge.deliver('REPLAYED SCROLLBACK'))
      act(() => bridge.deliver('live output chunk'))

      expect(term.write).toHaveBeenCalledTimes(2)
      expect(term.scrollToBottom).toHaveBeenCalledTimes(1)
      expect(term.refresh).toHaveBeenCalledTimes(1)
    })

    it('writes an incremental frame synchronously — no discretionary rAF in between', () => {
      const rafSpy = vi.spyOn(window, 'requestAnimationFrame').mockImplementation(() => 0)
      const term = new FakeTerminal()
      renderConnection(term)

      act(() => bridge.deliver('incremental chunk'))

      expect(asText(term.write.mock.calls[0][0])).toBe('incremental chunk')
      expect(term.write.mock.calls[0][1]).toEqual(expect.any(Function))
      expect(rafSpy).not.toHaveBeenCalled()
    })
  })

  describe('useTerminalConnection — snapshot frames (attach redraw / resize resync)', () => {
    it('writes a snapshot as one chunk that begins with RIS, with the repaint finalize', () => {
      const term = new FakeTerminal()
      renderConnection(term)

      act(() => bridge.deliverSnapshot('CLEAN REDRAW'))

      expect(term.order).toEqual([`write:${RIS}CLEAN REDRAW`])
      expect(term.reset).not.toHaveBeenCalled()
      expect(term.scrollToBottom).toHaveBeenCalledTimes(1)
      expect(term.refresh).toHaveBeenCalledWith(0, 39)
    })

    it('writes the frames around a snapshot in arrival order', () => {
      const term = new FakeTerminal()
      renderConnection(term)

      act(() => {
        bridge.deliver('stale')
        bridge.deliverSnapshot('S1')
        bridge.deliver('live')
        bridge.deliverSnapshot('S2')
        bridge.deliver('after')
      })

      expect(term.order).toEqual([
        'write:stale',
        `write:${RIS}S1`,
        'write:live',
        `write:${RIS}S2`,
        'write:after',
      ])
    })
  })

  describe('useTerminalConnection — a snapshot on a real xterm', () => {
    afterEach(() => {
      vi.restoreAllMocks()
    })

    it('never shows a blank row between the old screen and the snapshot', () => {
      const seen = rowZeroAcrossTasks(() => {
        bridge.deliver('old')
        bridge.deliverSnapshot('new')
      })
      expect(seen[0]).toBe('old')
      expect(seen.at(-1)).toBe('new')
      expect(seen).not.toContain('')
    })

    it("a torn-down connection's snapshot never lands after the new one's", () => {
      const seen = rowZeroAcrossTasks(
        () => bridge.deliverSnapshot('first'),
        (reattach) => reattach(),
        () => bridge.deliverSnapshot('second'),
      )
      expect(seen.at(-1)).toBe('second')
    })
  })

  describe('useTerminalConnection — teardown', () => {
    it('stops listening to the connection once unmounted', () => {
      const released = vi.fn()
      bridge.listen.mockImplementationOnce(() => released)
      const { unmount } = renderConnection(new FakeTerminal())
      expect(released).not.toHaveBeenCalled()
      unmount()
      expect(released).toHaveBeenCalledTimes(1)
    })
  })

  describe('useTerminalConnection — theme propagation', () => {
    beforeEach(() => {
      themeReg.listener = null
    })

    it('pushes the current theme to the daemon on attach', () => {
      renderConnection(new FakeTerminal())

      expect(bridge.setTheme).toHaveBeenCalledWith(
        expect.objectContaining({
          background: expect.any(String),
          foreground: expect.any(String),
          dark: expect.any(Boolean),
        }),
      )
    })

    it('re-pushes the theme when the app theme switches', () => {
      renderConnection(new FakeTerminal())

      act(() => themeReg.listener?.())

      expect(bridge.setTheme).toHaveBeenCalledTimes(2)
    })
  })

  describe('useTerminalConnection — exit is daemon-authoritative', () => {
    it('forwards a typed "exit" verbatim and does not end the terminal', async () => {
      vi.useFakeTimers()
      const onTerminalExit = vi.fn()
      const term = new FakeTerminal()
      renderConnection(term, { onTerminalExit })

      act(() => {
        term.type('exit')
        term.type('\r')
      })
      await act(async () => Promise.resolve())
      await act(async () => vi.runAllTimersAsync())
      vi.useRealTimers()

      expect(bridge.written.join('')).toBe('exit\r')
      expect(bridge.close).not.toHaveBeenCalled()
      expect(onTerminalExit).not.toHaveBeenCalled()
    })

    it('ends the terminal when the daemon sends its exit frame', () => {
      const onTerminalExit = vi.fn()
      renderConnection(new FakeTerminal(), { onTerminalExit })

      act(() => {
        bridge.deliver('bye')
        bridge.exit(0)
      })

      expect(onTerminalExit).toHaveBeenCalledExactlyOnceWith('sess-1')
    })
  })

  describe('useTerminalConnection — initial command', () => {
    it.each([
      [
        "runs a fresh shell's initial command once, on its first frame — no timer",
        true,
        ['npm test\n'],
      ],
      ['never runs it on a session this view merely re-attached to', false, []],
    ])('%s', (_case, created, sent) => {
      const { rerender } = renderConnectionRerenderable(new FakeTerminal(), {
        created,
        initialCommand: 'npm test',
      })
      expect(bridge.written).toEqual([])
      act(() => {
        bridge.deliverSnapshot('PROMPT$ ')
        bridge.deliver('more')
      })
      act(() => rerender({ created, initialCommand: 'npm test', updateSession: () => {} }))
      act(() => bridge.deliver('even more'))
      expect(bridge.written).toEqual(sent)
    })
  })

  describe('useTerminalConnection — input across a re-attach', () => {
    it('holds keystrokes typed with no connection and sends them, in order, once one arrives', () => {
      const term = new FakeTerminal()
      const first = bridge
      const { rerender } = renderConnectionRerenderable(term, {})
      act(() => rerender({ connection: null }))
      act(() => {
        term.type('ls')
        term.type('\r')
      })
      expect(first.written).toEqual([])
      act(() => reattachTo(rerender))
      expect(bridge.written).toEqual(['ls\r'])
    })
  })
})
