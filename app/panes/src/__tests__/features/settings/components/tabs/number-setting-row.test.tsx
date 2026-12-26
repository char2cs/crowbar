import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { NumberSettingRow } from '@/features/settings/components/tabs/number-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

afterEach(cleanup)

describe('NumberSettingRow', () => {
  it.each([
    ['shows the stored value', undefined, 'Tab Size'],
    ['labels the input from the current value', (n: number) => `Tab size is ${n}`, 'Tab size is 2'],
  ])('%s', (_name, ariaLabelOf, name) => {
    act(() =>
      useSettingsStore.setState({ settings: { ...getDefaultSettingsSnapshot(), tabSize: 2 } }),
    )
    render(
      <NumberSettingRow
        setting="tabSize"
        label="Tab Size"
        description="Spaces per tab"
        min="1"
        max="8"
        ariaLabelOf={ariaLabelOf}
      />,
    )
    expect(screen.getByRole('textbox', { name })).toHaveValue('2')
  })
})
