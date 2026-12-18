import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { KeybindingsSettings } from '@/features/settings/components/tabs/keybinding/keybindings-settings'
import { useKeymapStore } from '@/features/keymaps/stores/store'

beforeEach(() => {
  localStorage.clear()
  act(() => {
    useKeymapStore.getState().actions.resetOverrides()
    useKeymapStore.getState().actions.setPreset('default')
  })
})

describe('KeybindingsSettings', () => {
  it.each([['Preset'], ['Tabs'], ['Panes'], ['New tab']])('lists %s', (text) => {
    render(<KeybindingsSettings />)

    expect(screen.getAllByText(text).length).toBeGreaterThan(0)
  })

  it('offers resetting everything only once something is overridden', async () => {
    render(<KeybindingsSettings />)
    expect(screen.queryByRole('button', { name: 'Reset all custom keybindings' })).toBeNull()

    act(() => useKeymapStore.getState().actions.setOverride('tabs.new', 'mod+shift+y'))
    await userEvent.click(
      await screen.findByRole('button', { name: 'Reset all custom keybindings' }),
    )

    expect(useKeymapStore.getState().overrides).toEqual({})
  })
})
