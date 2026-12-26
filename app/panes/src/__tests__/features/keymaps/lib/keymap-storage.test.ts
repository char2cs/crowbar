import { beforeEach, describe, expect, it } from 'vitest'
import {
  OVERRIDES_KEY,
  PRESET_KEY,
  isChordMap,
  persist,
  readOverrides,
  readPreset,
} from '@/features/keymaps/lib/keymap-storage'

describe('keymap storage', () => {
  beforeEach(() => localStorage.clear())

  it.each([
    ['nothing stored', null, 'default'],
    ['a known preset', '"compact"', 'compact'],
    ['an unknown preset', '"nope"', 'default'],
    ['invalid JSON', '{', 'default'],
  ])('reads the preset with %s', (_label, raw, expected) => {
    if (raw !== null) localStorage.setItem(PRESET_KEY, raw)
    expect(readPreset()).toBe(expected)
  })

  it.each([
    ['nothing stored', null, {}],
    ['a chord map', '{"tabs.new":"mod+y"}', { 'tabs.new': 'mod+y' }],
    ['an array', '[1]', {}],
    ['invalid JSON', '{', {}],
  ])('reads the overrides with %s', (_label, raw, expected) => {
    if (raw !== null) localStorage.setItem(OVERRIDES_KEY, raw)
    expect(readOverrides()).toEqual(expected)
  })

  it('persists values as JSON', () => {
    persist(PRESET_KEY, 'compact')
    expect(localStorage.getItem(PRESET_KEY)).toBe('"compact"')
  })

  it.each([
    [{}, true],
    [[], false],
    [null, false],
    ['x', false],
  ])('recognises chord map %j as %s', (value, expected) => {
    expect(isChordMap(value)).toBe(expected)
  })
})
