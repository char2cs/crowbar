import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/bridge/platform', () => ({ IS_MAC: false, IS_MOBILE: false, APPLE_KEYBOARD: false }))

import {
  normalizeChord,
  eventMatchesChord,
  formatChord,
  chordFromEvent,
} from '@/features/keymaps/lib/chord'

describe('normalizeChord', () => {
  it.each([
    ['accepts modifiers in any order and lowercases the key', 'Shift+Mod+T', 'mod+shift+t'],
    ['maps cmd to mod', 'cmd+\\', 'mod+\\'],
    ['maps option to alt', 'option+arrowleft', 'alt+arrowleft'],
    ['maps meta to mod', 'meta+k', 'mod+k'],
    ['returns empty for empty input', '', ''],
    ['returns empty for a bare modifier', 'mod+shift', ''],
    ['orders modifiers mod, shift, alt', 'alt+shift+mod+k', 'mod+shift+alt+k'],
    ['orders mod before alt', 'alt+mod+arrowright', 'mod+alt+arrowright'],
  ])('%s', (_label, input, expected) => {
    expect(normalizeChord(input)).toBe(expected)
  })
})

describe('eventMatchesChord (non-mac: mod = ctrl)', () => {
  const ev = (init: Partial<KeyboardEvent>) => init as KeyboardEvent

  it('matches when ctrl maps to mod and key + modifiers line up', () => {
    expect(
      eventMatchesChord(ev({ key: '\\', ctrlKey: true, shiftKey: false, altKey: false }), 'mod+\\'),
    ).toBe(true)
  })

  it('does not match when a modifier differs', () => {
    expect(
      eventMatchesChord(ev({ key: '\\', ctrlKey: true, shiftKey: true, altKey: false }), 'mod+\\'),
    ).toBe(false)
    expect(
      eventMatchesChord(ev({ key: '\\', metaKey: true, ctrlKey: false, altKey: false }), 'mod+\\'),
    ).toBe(false)
  })
})

describe('formatChord (non-mac labels)', () => {
  it('renders Ctrl/Shift/Alt with arrow glyphs and a + separator', () => {
    expect(formatChord('mod+shift+t')).toBe('Ctrl+Shift+T')
    expect(formatChord('mod+alt+arrowleft')).toBe('Ctrl+Alt+←')
  })
})

describe('backtick chord', () => {
  it('round-trips through the normalizer, the recorder, the matcher and the label', () => {
    expect(normalizeChord('mod+`')).toBe('mod+`')
    const event = new KeyboardEvent('keydown', { key: '`', ctrlKey: true })
    expect(chordFromEvent(event)).toBe('mod+`')
    expect(eventMatchesChord(event, 'mod+`')).toBe(true)
    expect(formatChord('mod+`')).toBe('Ctrl+`')
  })
})
