import { beforeEach, describe, expect, it } from 'vitest'
import { useKeymapStore } from '@/features/keymaps/stores/store'

const actions = () => useKeymapStore.getState().actions

describe('keymap store', () => {
  beforeEach(() => {
    actions().resetOverrides()
    actions().setPreset('default')
  })

  it('normalizes and stores an override', () => {
    actions().setOverride('tabs.new', 'Shift+Mod+X')
    expect(useKeymapStore.getState().overrides).toEqual({ 'tabs.new': 'mod+shift+x' })
  })

  it('clears an override and ignores an absent one', () => {
    actions().setOverride('tabs.new', 'mod+y')
    actions().clearOverride('tabs.new')
    actions().clearOverride('tabs.new')
    expect(useKeymapStore.getState().overrides).toEqual({})
  })

  it('sets the preset', () => {
    actions().setPreset('compact')
    expect(useKeymapStore.getState().preset).toBe('compact')
  })

  it.each([
    [{ 'tabs.new': 'mod+y' }, { 'tabs.new': 'mod+y' }],
    [[], {}],
    [null, {}],
  ])('adopts shell overrides %j', (input, expected) => {
    actions().adoptShellOverrides(input)
    expect(useKeymapStore.getState().overrides).toEqual(expected)
  })
})
