import { describe, expect, it } from 'vitest'
import { followWindowHeader, windowHeader } from '@/entries/follow-window-header'
import type { WindowHeader } from '@/sdk/window-header'

describe('followWindowHeader', () => {
  it('keeps the latest room the shell told the page until it stops listening', () => {
    let tell: (header: WindowHeader) => void = () => {}
    const stop = followWindowHeader({
      onWindowHeader: (listener) => {
        tell = listener
        return () => {
          tell = () => {}
        }
      },
    })
    tell({ inset: 38, height: 42, close: false })
    expect(windowHeader.getState()).toEqual({ inset: 38, height: 42, close: false })
    stop()
    tell({ inset: 0, height: 0, close: false })
    expect(windowHeader.getState()).toEqual({ inset: 38, height: 42, close: false })
    windowHeader.setState(windowHeader.getInitialState(), true)
  })
})
