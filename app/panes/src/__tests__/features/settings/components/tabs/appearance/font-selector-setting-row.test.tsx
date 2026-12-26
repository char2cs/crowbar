import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { FontSelectorSettingRow } from '@/features/settings/components/tabs/appearance/font-selector-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('FontSelectorSettingRow', () => {
  it('writes the picked font to its setting', async () => {
    render(
      <FontSelectorSettingRow
        setting="uiFontFamily"
        label="UI Font"
        description="Interface font"
      />,
    )

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: /CalSansUI/ }))

    expect(useSettingsStore.getState().settings.uiFontFamily).toBe('CalSansUI')
  })
})
