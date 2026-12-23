import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { CustomSearchUrlSettingRow } from '@/features/settings/components/tabs/browser/custom-search-url-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const withUrl = (browserCustomSearchUrl: string) =>
  act(() =>
    useSettingsStore.setState({
      settings: { ...getDefaultSettingsSnapshot(), browserCustomSearchUrl },
    }),
  )

beforeEach(() => withUrl(''))

describe('CustomSearchUrlSettingRow', () => {
  it.each([
    ['empty', '', false],
    ['a usable template', 'https://kagi.com/search?q=%s', false],
    ['a template without the query marker', 'https://kagi.com/search', true],
  ])('treats %s as invalid=%s', (_name, url, invalid) => {
    withUrl(url)

    render(<CustomSearchUrlSettingRow />)

    expect(screen.getByRole('textbox').getAttribute('aria-invalid') === 'true').toBe(invalid)
    expect(screen.queryByText(/Must be an http\(s\) address/) !== null).toBe(invalid)
  })
})
