import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useIsTouchDevice } from '@/hooks/use-is-touch-device'

describe('useIsTouchDevice', () => {
  it('detects touch support on mount and again on resize', () => {
    const { result } = renderHook(() => useIsTouchDevice())
    expect(result.current).toBe(true)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })
    expect(result.current).toBe(true)
  })
})
