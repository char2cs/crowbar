import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { usePageHasKeyboard } from '@/hooks/use-page-has-keyboard'

describe('usePageHasKeyboard', () => {
  afterEach(() => vi.restoreAllMocks())

  it('follows the page gaining and losing the keyboard', () => {
    const hasFocus = vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    const { result } = renderHook(() => usePageHasKeyboard())
    expect(result.current).toBe(true)

    for (const [held, event] of [
      [false, 'blur'],
      [true, 'focus'],
    ] as const) {
      hasFocus.mockReturnValue(held)
      act(() => {
        window.dispatchEvent(new Event(event))
      })
      expect(result.current).toBe(held)
    }
  })
})
