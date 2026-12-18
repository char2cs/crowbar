import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useFontSettingField } from '@/features/settings/hooks/use-font-setting-field'
import { useSettingsStore } from '@/features/settings/store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('useFontSettingField', () => {
  it('replaces a stored font that is not available with the default', () => {
    act(() =>
      useSettingsStore.setState({
        settings: { ...getDefaultSettingsSnapshot(), fontFamily: 'Nonexistent Font' },
      }),
    )

    renderHook(() => useFontSettingField('fontFamily', true))

    expect(useSettingsStore.getState().settings.fontFamily).toBe('Geist Mono Variable')
  })

  it('leaves an available font alone', () => {
    const { result } = renderHook(() => useFontSettingField('uiFontFamily', false))

    expect(result.current.resolvedValue).toBe(useSettingsStore.getState().settings.uiFontFamily)
  })
})
