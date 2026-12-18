import { describe, expect, it } from 'vitest'
import { stripControlChars } from '@/features/terminal/lib/input/control-chars'

describe('stripControlChars', () => {
  it.each([
    ['plain text', 'ls -la', 'ls -la'],
    ['C0 controls', 'a\x00b\x07c\x1fd', 'abcd'],
    ['DEL', 'a\x7fb', 'ab'],
    ['the C1 CSI byte', 'a\x9bb', 'ab'],
    ['unicode text', 'héllo ✻', 'héllo ✻'],
    ['an empty string', '', ''],
  ])('handles %s', (_case, input, expected) => {
    expect(stripControlChars(input)).toBe(expected)
  })
})
