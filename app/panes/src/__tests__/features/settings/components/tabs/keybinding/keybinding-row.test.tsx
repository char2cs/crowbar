import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Command } from '@/features/keymaps/types/command/command'
import type { EffectiveBinding } from '@/features/keymaps/types/effective-binding'
import { KeybindingRow } from '@/features/settings/components/tabs/keybinding/keybinding-row'

const command: Command = {
  id: 'tabs.new',
  label: 'New tab',
  category: 'Tabs',
  defaultChord: 'mod+t',
  liveEditable: true,
}
const binding = (source: EffectiveBinding['source']): EffectiveBinding => ({
  commandId: 'tabs.new',
  chord: 'mod+t',
  source,
})

const row = (patch: Partial<Parameters<typeof KeybindingRow>[0]> = {}) => (
  <KeybindingRow
    command={command}
    binding={binding('default')}
    conflictCommandIds={[]}
    isOverridden={false}
    onCapture={vi.fn()}
    onReset={vi.fn()}
    {...patch}
  />
)

describe('KeybindingRow', () => {
  it('renders nothing without a binding', () => {
    const { container } = render(row({ binding: undefined }))

    expect(container).toBeEmptyDOMElement()
  })

  it.each([
    ['default', null],
    ['user', 'custom'],
    ['preset', 'preset'],
  ] as const)('labels a %s binding with %s', (source, badge) => {
    render(row({ binding: binding(source) }))

    expect(screen.getByText('New tab')).toBeInTheDocument()
    expect(screen.queryByText('custom') !== null).toBe(badge === 'custom')
    expect(screen.queryByText('preset') !== null).toBe(badge === 'preset')
  })

  it('marks a command that cannot be edited live', () => {
    render(row({ command: { ...command, liveEditable: false } }))

    expect(screen.getByText('display-only')).toBeInTheDocument()
  })

  it('offers a reset only for an overridden binding', async () => {
    const onReset = vi.fn()
    const { rerender } = render(row({ onReset }))
    expect(screen.queryByRole('button', { name: 'Reset' })).toBeNull()

    rerender(row({ onReset, isOverridden: true }))
    await userEvent.click(screen.getByRole('button', { name: 'Reset' }))

    expect(onReset).toHaveBeenCalledTimes(1)
  })
})
