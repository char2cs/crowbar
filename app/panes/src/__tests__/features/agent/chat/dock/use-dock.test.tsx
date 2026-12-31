import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { hearDockRooms } from '@/__tests__/__fixtures__/shell/dock-frames'
import { leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { useDock } from '@/features/agent/chat/dock/use-dock'

vi.mock('@/lib/styling/layout-size', () => ({ layoutHeight: (el: HTMLElement) => el.offsetHeight }))

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  leaveShell()
})

describe('useDock', () => {
  it('tells the phone the room of the dock while there is one', () => {
    const rooms = hearDockRooms()
    const { result } = renderHook(() => useDock())
    act(() => result.current.dockRef(document.createElement('div')))
    act(() => result.current.dockRef(null))
    expect(rooms()).toEqual([100, 0])
  })

  it('has the new height committed by the time the observer returns, before a paint', () => {
    let resized = () => {}
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(report: () => void) {
          resized = report
        }
        observe() {}
        disconnect() {}
      },
    )
    let height = 60
    const node = document.createElement('div')
    Object.defineProperty(node, 'offsetHeight', { get: () => height })
    const { result } = renderHook(() => useDock())
    act(() => result.current.dockRef(node))

    height = 80
    resized()

    expect(result.current.dockHeight).toBe(80)
  })
})
