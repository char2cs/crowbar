import { describe, expect, it } from 'vitest'
import { keybindingToDisplay } from '@/features/keymaps/lib/keybinding-display'

describe('keybindingToDisplay', () => {
  it.each([
    ['shift+ctrl+k', ['Ctrl', '⇧', 'K']],
    ['ctrl+ctrl+a', ['Ctrl', 'A']],
    ['enter', ['Enter']],
    ['esc', ['Escape']],
    ['space', ['Space']],
    ['up', ['Up']],
    ['f5', ['F5']],
    ['ctrl+k ctrl+s', ['Ctrl', 'K', 'Ctrl', 'S']],
    ['ctrl+', ['Ctrl']],
    ['', []],
  ])('renders %s', (binding, expected) => {
    const rendered = keybindingToDisplay(binding)
    expect(rendered.map((key) => key.replace('⇧', 'Shift'))).toEqual(
      expected.map((key) => key.replace('⇧', 'Shift')),
    )
  })

  it.each([
    ['mod+s', 1],
    ['mod+shift+s', 2],
  ])('treats mod as the primary modifier in %s', (binding, modifierCount) => {
    expect(keybindingToDisplay(binding)).toHaveLength(modifierCount + 1)
  })
})
