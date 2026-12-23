import { act, cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { SwitchSettingRow } from '@/features/settings/components/tabs/switch-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

afterEach(cleanup)

describe('SwitchSettingRow', () => {
  it('toggles its setting and restores the default through the reset button', async () => {
    const initial = getDefaultSettingsSnapshot().wordWrap
    render(<SwitchSettingRow setting="wordWrap" label="Word Wrap" description="Wrap lines" />)

    await userEvent.click(screen.getByRole('switch', { name: 'Word Wrap' }))
    await waitFor(() => expect(useSettingsStore.getState().settings.wordWrap).toBe(!initial))

    await userEvent.click(screen.getByRole('button', { name: 'Reset Word Wrap' }))
    await waitFor(() => expect(useSettingsStore.getState().settings.wordWrap).toBe(initial))
  })
})
