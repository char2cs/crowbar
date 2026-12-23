import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { SelectSettingRow } from '@/features/settings/components/tabs/select-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const options = [
  { value: 'default', label: 'Default' },
  { value: 'compact', label: 'Compact' },
]

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('SelectSettingRow', () => {
  it('shows the stored value and writes the picked option', async () => {
    render(
      <SelectSettingRow
        setting="fileTreeDensity"
        label="Density"
        description="Row spacing"
        options={options}
      />,
    )
    expect(screen.getByRole('combobox')).toHaveTextContent('Default')

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: 'Compact' }))

    expect(useSettingsStore.getState().settings.fileTreeDensity).toBe('compact')
  })
})
