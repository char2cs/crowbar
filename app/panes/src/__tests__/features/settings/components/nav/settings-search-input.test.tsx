import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { SettingsSearchInput } from '@/features/settings/components/nav/settings-search-input'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

afterEach(() => act(() => useSettingsStore.getState().clearSearch()))

describe('SettingsSearchInput', () => {
  it('writes what the user types into the search query', async () => {
    render(<SettingsSearchInput />)

    await userEvent.type(screen.getByPlaceholderText('Search settings...'), 'font')

    expect(useSettingsStore.getState().search.query).toBe('font')
  })

  it('shows the current query', () => {
    act(() => useSettingsStore.getState().setSearchQuery('theme'))

    render(<SettingsSearchInput />)

    expect(screen.getByPlaceholderText('Search settings...')).toHaveValue('theme')
  })
})
