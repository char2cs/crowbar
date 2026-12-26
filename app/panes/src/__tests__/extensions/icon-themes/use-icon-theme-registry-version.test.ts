import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'
import { useIconThemeRegistryVersion } from '@/extensions/icon-themes/use-icon-theme-registry-version'

describe('useIconThemeRegistryVersion', () => {
  it('re-renders with a higher version when the registry changes', () => {
    const { result } = renderHook(() => useIconThemeRegistryVersion())
    const before = result.current
    act(() => iconThemeRegistry.notifyChanged())
    expect(result.current).toBeGreaterThan(before)
  })
})
