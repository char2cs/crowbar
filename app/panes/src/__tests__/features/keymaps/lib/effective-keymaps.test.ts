import { describe, expect, it } from 'vitest'
import {
  findConflictingCommands,
  getEffectiveBindings,
  getEffectiveChordMap,
} from '@/features/keymaps/lib/effective-keymaps'
import { TAB_NEW, TAB_NEW_TERMINAL, TAB_REOPEN_CLOSED } from '@/features/keymaps/lib/registry'

describe('effective keymaps', () => {
  it.each([
    ['the default chord', 'default', {}, TAB_NEW, 'default', 'mod+t'],
    ['a preset chord', 'compact', {}, TAB_REOPEN_CLOSED, 'preset', 'mod+shift+r'],
    [
      'a normalized user override',
      'compact',
      { [TAB_NEW]: 'Shift+Mod+X' },
      TAB_NEW,
      'user',
      'mod+shift+x',
    ],
  ] as const)('resolves %s', (_label, preset, overrides, commandId, source, chord) => {
    const binding = getEffectiveBindings({ preset, overrides }).find(
      (b) => b.commandId === commandId,
    )
    expect(binding).toEqual({ commandId, chord, source })
  })

  it('maps every command to its effective chord', () => {
    const map = getEffectiveChordMap({ preset: 'default', overrides: { [TAB_NEW]: 'mod+y' } })
    expect(map[TAB_NEW]).toBe('mod+y')
    expect(map[TAB_NEW_TERMINAL]).toBe('mod+j')
  })

  it('finds other commands sharing the chord', () => {
    const opts = { preset: 'default', overrides: { [TAB_NEW_TERMINAL]: 'mod+t' } } as const
    expect(findConflictingCommands(TAB_NEW, 'Mod+T', opts)).toEqual([TAB_NEW_TERMINAL])
  })

  it('reports no conflicts for an empty chord', () => {
    expect(findConflictingCommands(TAB_NEW, '', { preset: 'default', overrides: {} })).toEqual([])
  })
})
