import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { TerminalSettings } from '@/features/settings/components/tabs/terminal/terminal-settings'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('TerminalSettings', () => {
  it.each([['Typography'], ['Cursor'], ['Font Family'], ['Scrollback'], ['Cursor Width']])(
    'offers %s',
    (label) => {
      render(<TerminalSettings />)

      expect(screen.getAllByText(label).length).toBeGreaterThan(0)
    },
  )

  it('writes the chosen cursor style', async () => {
    render(<TerminalSettings />)

    await userEvent.click(screen.getAllByRole('combobox')[1])
    await userEvent.click(await screen.findByRole('option', { name: 'Bar' }))

    expect(useSettingsStore.getState().settings.terminalCursorStyle).toBe('bar')
  })
})
