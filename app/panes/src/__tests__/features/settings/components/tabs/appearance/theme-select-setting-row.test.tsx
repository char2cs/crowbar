import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { ThemeSelectSettingRow } from '@/features/settings/components/tabs/appearance/theme-select-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const themes = [
  { id: 'crowbar', name: 'Crowbar' },
  { id: 'frosted', name: 'Frosted' },
]
const registry = {
  getAllThemes: () => themes,
  getTheme: (id: string) => themes.find((t) => t.id === id),
  onRegistryChange: () => () => {},
}

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('ThemeSelectSettingRow', () => {
  it('lists registry themes and writes the chosen one', async () => {
    render(
      <ThemeSelectSettingRow
        setting="theme"
        registry={registry}
        label="Color Theme"
        description="Pick one"
      />,
    )

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: 'Frosted' }))

    expect(useSettingsStore.getState().settings.theme).toBe('frosted')
  })
})
