import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { usePageHasKeyboard } from '@/hooks/use-page-has-keyboard'

function pageKeyboard(event: 'focus' | 'blur') {
  vi.spyOn(document, 'hasFocus').mockReturnValue(event === 'focus')
  act(() => {
    window.dispatchEvent(new Event(event))
  })
}

describe('usePageHasKeyboard', () => {
  afterEach(() => vi.restoreAllMocks())

  it('follows the page gaining and losing the keyboard', () => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    const { result } = renderHook(() => usePageHasKeyboard())
    expect(result.current).toBe(true)

    pageKeyboard('blur')
    expect(result.current).toBe(false)

    pageKeyboard('focus')
    expect(result.current).toBe(true)
  })
})
