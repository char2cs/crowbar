import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { PatternListSettingRow } from '@/features/settings/components/tabs/files/pattern-list-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

const patterns = () => useSettingsStore.getState().settings.hiddenFilePatterns

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

const renderRow = () =>
  render(
    <PatternListSettingRow setting="hiddenFilePatterns" label="Hidden files" placeholder="*.log" />,
  )

describe('PatternListSettingRow', () => {
  it('shows the stored patterns comma separated', () => {
    act(() =>
      useSettingsStore.setState({
        settings: { ...getDefaultSettingsSnapshot(), hiddenFilePatterns: ['a', 'b'] },
      }),
    )

    renderRow()

    expect(screen.getByLabelText('Hidden files')).toHaveValue('a, b')
  })

  it.each([
    ['on blur', async () => userEvent.tab()],
    ['on Enter', async () => userEvent.keyboard('{Enter}')],
  ])('commits trimmed non-empty patterns %s', async (_name, commit) => {
    renderRow()
    const field = screen.getByLabelText('Hidden files')
    await userEvent.clear(field)
    await userEvent.type(field, ' x ,, y ')

    await commit()

    expect(patterns()).toEqual(['x', 'y'])
  })
})

it('takes path patterns literally', () => {
  renderRow()
  expectLiteralText(screen.getByLabelText('Hidden files'))
})
