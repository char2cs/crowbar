import { describe, it, expect } from 'vitest'
import { sanitizeTerminalTitle } from '@/features/terminal/lib/session/terminal-title'

const PROMPT_IN_OSC =
  'crowbar [\x1b[01;32m0\x1b[00m] % \x1b[K\x1b[?1h\x1b=\x1b[?2004h ls -larph' +
  '\x1b[?1l\x1b>\x1b[?2004l \x1b]2;ls -G -larph'

describe('sanitizeTerminalTitle', () => {
  it.each([
    ['a clean app-set title', 'vim README.md', 'vim README.md'],
    ['a title with a symbol', '✻ Claude Code', '✻ Claude Code'],
    ['a title with flags', 'ls -G -larph', 'ls -G -larph'],
    ['a bracketed tag', '[WIP] feature', '[WIP] feature'],
    ['a bracketed count', 'build [2/5]', 'build [2/5]'],
    ['an array index', 'array[0].ts', 'array[0].ts'],
    ['stray C0 and DEL bytes without an ESC', 'a\x07b\x7fc', 'abc'],
    ['a trailing NUL', 'tail\x00', 'tail'],
  ])('keeps %s', (_case, raw, expected) => {
    expect(sanitizeTerminalTitle(raw)).toBe(expected)
  })

  it.each([
    ['the garbled prompt-in-OSC title seen on restore', PROMPT_IN_OSC],
    ['ESC-stripped prompt garbage', 'Rabbyte [01;32m0[00m] % [?1h='],
    ['ESC-stripped colour codes', 'crowbar [01;32m0[00m] %'],
    ['ESC-stripped clear screen', '[2J[H clean'],
    ['a raw ESC two-byte Fe sequence', 'foo\x1b=bar'],
    ['a raw ESC greater-than sequence', 'foo\x1b>bar'],
    ['a raw ESC colour sequence', '\x1b[31mred\x1b[0m'],
    ['an empty string', ''],
    ['blank input', '   '],
    ['control-only input', '\x07\x00'],
  ])('returns empty for %s', (_case, raw) => {
    expect(sanitizeTerminalTitle(raw)).toBe('')
  })
})
