import { describe, it, expect } from 'vitest'
import { resolveKeyOverride } from '@/features/terminal/lib/input/terminal-key-overrides'

const kd = (init: Partial<KeyboardEvent>): KeyboardEvent =>
  ({
    type: 'keydown',
    key: 'a',
    shiftKey: false,
    altKey: false,
    ctrlKey: false,
    metaKey: false,
    ...init,
  }) as KeyboardEvent

describe('resolveKeyOverride', () => {
  it.each([
    ['Shift+Enter', { key: 'Enter', shiftKey: true }, '\x1b[13;2u'],
    ['Alt+Enter', { key: 'Enter', altKey: true }, '\x1b[13;3u'],
    ['plain Enter, which xterm already sends as CR', { key: 'Enter' }, null],
    ['Ctrl+U, which xterm already handles', { key: 'u', ctrlKey: true }, null],
    ['Shift+Tab, which xterm already handles', { key: 'Tab', shiftKey: true }, null],
    ['Alt+ArrowLeft, which xterm already handles', { key: 'ArrowLeft', altKey: true }, null],
    ['Alt+Backspace, which xterm already handles', { key: 'Backspace', altKey: true }, null],
    ['Cmd+Shift+Enter, an app shortcut', { key: 'Enter', metaKey: true, shiftKey: true }, null],
    ['Ctrl+Shift+Enter, an app shortcut', { key: 'Enter', ctrlKey: true, shiftKey: true }, null],
    ['a keyup', { type: 'keyup', key: 'Enter', shiftKey: true }, null],
    ['a keypress', { type: 'keypress', key: 'Enter', shiftKey: true }, null],
  ])('maps %s', (_case, init, expected) => {
    expect(resolveKeyOverride(kd(init))).toBe(expected)
  })
})
