import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Command } from '@/features/keymaps/types/command/command'
import { RebindControl } from '@/features/settings/components/tabs/keybinding/rebind-control'

const command: Command = {
  id: 'tabs.new',
  label: 'New tab',
  category: 'Tabs',
  defaultChord: 'mod+t',
  liveEditable: true,
}
const binding = { commandId: 'tabs.new', chord: 'mod+t', source: 'default' as const }

const control = (patch: Partial<Parameters<typeof RebindControl>[0]> = {}) => (
  <RebindControl
    command={command}
    binding={binding}
    conflictCommandIds={[]}
    onCapture={vi.fn()}
    {...patch}
  />
)

describe('RebindControl', () => {
  it('captures the next chord after it is armed', async () => {
    const onCapture = vi.fn()
    render(control({ onCapture }))

    await userEvent.click(screen.getByRole('button'))
    expect(screen.getByRole('button')).toHaveTextContent('Press keys…')
    act(() => {
      window.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'j', ctrlKey: true, cancelable: true }),
      )
    })

    expect(onCapture).toHaveBeenCalledTimes(1)
  })

  it.each([
    [
      'is disabled for a display-only command',
      { command: { ...command, liveEditable: false } },
      /.+/,
      true,
    ],
    ['shows Unbound for an empty chord', { binding: { ...binding, chord: '' } }, /Unbound/, false],
  ])('%s', (_name, patch, text, disabled) => {
    render(control(patch))

    const button = screen.getByRole('button')
    expect(button).toHaveTextContent(text)
    expect(button.hasAttribute('disabled')).toBe(disabled)
  })
})
