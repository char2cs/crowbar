import { describe, expect, it } from 'vitest'
import {
  KEYMAP_PRESET_OPTIONS,
  getPreset,
  isKeymapPresetId,
} from '@/features/keymaps/defaults/keybinding-presets'

describe('keybinding presets', () => {
  it.each([
    ['default', true],
    ['compact', true],
    ['other', false],
    [3, false],
  ])('isKeymapPresetId(%j) is %s', (value, expected) => {
    expect(isKeymapPresetId(value)).toBe(expected)
  })

  it('returns the preset for each option', () => {
    expect(KEYMAP_PRESET_OPTIONS.map((o) => getPreset(o.value).id)).toEqual(['default', 'compact'])
  })
})
