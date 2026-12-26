import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { isDarkMode, useThemeVersion } from '@/features/editor/palette/use-theme-version'

afterEach(() => {
  document.documentElement.className = ''
})

describe('isDarkMode', () => {
  it.each([
    ['dark', true],
    ['light', false],
    ['', false],
  ])('class %j gives %s', (className, expected) => {
    document.documentElement.className = className
    expect(isDarkMode()).toBe(expected)
  })
})

describe('useThemeVersion', () => {
  it('bumps when the root class changes', async () => {
    const { result } = renderHook(() => useThemeVersion())
    const before = result.current
    await act(async () => {
      document.documentElement.classList.add('dark')
      await Promise.resolve()
    })
    expect(result.current).toBeGreaterThan(before)
  })

  it('keeps the version when an unrelated attribute changes', async () => {
    const { result } = renderHook(() => useThemeVersion())
    const before = result.current
    await act(async () => {
      document.documentElement.setAttribute('data-x', '1')
      await Promise.resolve()
    })
    expect(result.current).toBe(before)
  })
})
