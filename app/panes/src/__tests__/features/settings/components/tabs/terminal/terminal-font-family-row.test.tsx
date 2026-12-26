import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { TerminalFontFamilyRow } from '@/features/settings/components/tabs/terminal/terminal-font-family-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useFontStore } from '@/features/settings/stores/font-store'

const mono = (family: string) => ({ name: family, family, style: 'Regular', is_monospace: true })

beforeEach(() => {
  act(() => {
    useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() })
    useFontStore.setState({ monospaceFonts: [mono('Menlo'), mono('Hack Nerd Font')] })
  })
})

describe('TerminalFontFamilyRow', () => {
  it('offers installed monospace fonts and writes the pick', async () => {
    render(<TerminalFontFamilyRow />)

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: 'Menlo' }))

    expect(useSettingsStore.getState().settings.terminalFontFamily).toBe('Menlo')
  })
})
