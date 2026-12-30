import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useDock } from '@/features/agent/chat/dock/use-dock'

vi.mock('@/lib/styling/layout-size', () => ({ layoutHeight: (el: HTMLElement) => el.offsetHeight }))

afterEach(() => vi.unstubAllGlobals())

describe('useDock', () => {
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
