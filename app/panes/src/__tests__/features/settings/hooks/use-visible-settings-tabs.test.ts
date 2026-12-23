import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { useVisibleSettingsTabs } from '@/features/settings/hooks/use-visible-settings-tabs'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

const tabs = [
  { id: 'appearance', label: 'Appearance' },
  { id: 'terminal', label: 'Terminal' },
] as SettingsTabItem[]

afterEach(() => act(() => useSettingsStore.getState().clearSearch()))

describe('useVisibleSettingsTabs', () => {
  it('shows every tab without a search', () => {
    const { result } = renderHook(() => useVisibleSettingsTabs(tabs))

    expect(result.current).toHaveLength(2)
  })

  it('shows only tabs with a search hit', () => {
    act(() =>
      useSettingsStore.setState((state) => {
        state.search.query = 'cursor'
        state.search.results = [{ tab: 'terminal', score: 1 } as never]
      }),
    )

    const { result } = renderHook(() => useVisibleSettingsTabs(tabs))

    expect(result.current.map((t) => t.id)).toEqual(['terminal'])
  })
})
