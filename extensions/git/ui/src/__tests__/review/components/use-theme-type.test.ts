import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { useThemeType } from '@/review/components/use-theme-type'

afterEach(() => {
  document.documentElement.style.removeProperty('--theme-type')
})

describe('useThemeType', () => {
  it('is light until the host publishes a dark theme', () => {
    const { result } = renderHook(() => useThemeType())

    expect(result.current).toBe('light')
  })

  it('follows the theme type the host publishes', async () => {
    document.documentElement.style.setProperty('--theme-type', 'dark')
    const { result } = renderHook(() => useThemeType())
    expect(result.current).toBe('dark')

    act(() => document.documentElement.style.setProperty('--theme-type', 'light'))

    await waitFor(() => expect(result.current).toBe('light'))
  })
})
