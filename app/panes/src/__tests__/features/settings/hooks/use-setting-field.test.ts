import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingField } from '@/features/settings/hooks/use-setting-field'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('useSettingField', () => {
  it('reports the stored value and that it matches the default', () => {
    const { result } = renderHook(() => useSettingField('tabSize'))
    expect(result.current.value).toBe(getDefaultSettingsSnapshot().tabSize)
    expect(result.current.canReset).toBe(false)
  })

  it('stores a new value, offers a reset, and resets to the default', async () => {
    const { result } = renderHook(() => useSettingField('tabSize'))
    const fallback = getDefaultSettingsSnapshot().tabSize

    act(() => result.current.set(fallback + 1))
    await waitFor(() => expect(result.current.value).toBe(fallback + 1))
    expect(result.current.canReset).toBe(true)

    act(() => result.current.reset())
    await waitFor(() => expect(result.current.value).toBe(fallback))
    expect(result.current.canReset).toBe(false)
  })
})
