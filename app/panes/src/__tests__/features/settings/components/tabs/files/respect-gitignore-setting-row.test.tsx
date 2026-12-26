import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { RespectGitignoreSettingRow } from '@/features/settings/components/tabs/files/respect-gitignore-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const shown = () => useSettingsStore.getState().settings.showGitignoredFilesInFileTree

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('RespectGitignoreSettingRow', () => {
  it('inverts the stored flag onto the switch and back', async () => {
    const before = shown()
    render(<RespectGitignoreSettingRow />)
    const toggle = screen.getByRole('switch')
    expect(toggle.getAttribute('aria-checked')).toBe(String(!before))

    await userEvent.click(toggle)

    expect(shown()).toBe(!before)
  })
})
