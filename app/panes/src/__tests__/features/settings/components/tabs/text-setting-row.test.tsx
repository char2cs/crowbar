import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { TextSettingRow } from '@/features/settings/components/tabs/text-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('TextSettingRow', () => {
  it.each([
    ['valid', undefined, null],
    ['invalid', true, 'true'],
  ])('marks the input %s', (_name, invalid, attribute) => {
    render(
      <TextSettingRow
        setting="browserHomepage"
        label="Homepage"
        description="Start page"
        placeholder="example.com"
        invalid={invalid}
      />,
    )

    expect(screen.getByPlaceholderText('example.com').getAttribute('aria-invalid')).toBe(attribute)
  })

  it('writes what the user types', async () => {
    render(
      <TextSettingRow
        setting="browserHomepage"
        label="Homepage"
        description="Start page"
        placeholder="example.com"
      />,
    )

    await userEvent.type(screen.getByPlaceholderText('example.com'), 'a.io')

    expect(useSettingsStore.getState().settings.browserHomepage).toBe('a.io')
  })
})

it('takes an address or path setting literally', () => {
  render(
    <TextSettingRow setting="browserHomepage" label="Homepage" description="d" placeholder="p" />,
  )
  expectLiteralText(screen.getByPlaceholderText('p'))
})
