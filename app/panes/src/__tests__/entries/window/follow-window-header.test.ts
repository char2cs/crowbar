import { describe, expect, it } from 'vitest'
import { followWindowHeader, windowHeader } from '@/entries/window/follow-window-header'
import type { WindowHeader } from '@/sdk/layout/window-header'

type Listener = (header: WindowHeader) => void

const nobodyListens = () => {}

function fakeShell() {
  const listeners = new Set<Listener>()
  const onWindowHeader = (listener: Listener) => {
    listeners.add(listener)
    return nobodyListens
  }
  const tell = (header: WindowHeader) => listeners.forEach((listener) => listener(header))
  return { onWindowHeader, tell }
}

describe('followWindowHeader', () => {
  it('keeps the latest room the shell told the page', () => {
    const shell = fakeShell()
    followWindowHeader(shell)
    shell.tell({ inset: 38, height: 42, close: true })
    shell.tell({ inset: 38, height: 30, close: false })
    expect(windowHeader.getState()).toEqual({ inset: 38, height: 30, close: false })
    windowHeader.setState(windowHeader.getInitialState(), true)
  })
})
