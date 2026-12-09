import { describe, expect, it } from 'vitest'
import { followWindowHeader, windowHeader } from '@/entries/follow-window-header'
import type { WindowHeader } from '@/sdk/window-header'

function fakeShell() {
  const listeners = new Set<(header: WindowHeader) => void>()
  return {
    onWindowHeader: (listener: (header: WindowHeader) => void) => (
      listeners.add(listener),
      () => void listeners.delete(listener)
    ),
    tell: (header: WindowHeader) => listeners.forEach((listener) => listener(header)),
  }
}

describe('followWindowHeader', () => {
  it('keeps the latest room the shell told the page until it stops listening', () => {
    const shell = fakeShell()
    const stop = followWindowHeader(shell)
    shell.tell({ inset: 38, height: 42, close: false })
    expect(windowHeader.getState()).toEqual({ inset: 38, height: 42, close: false })
    stop()
    shell.tell({ inset: 0, height: 0, close: false })
    expect(windowHeader.getState()).toEqual({ inset: 38, height: 42, close: false })
    windowHeader.setState(windowHeader.getInitialState(), true)
  })
})
