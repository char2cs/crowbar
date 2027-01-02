import { describe, expect, it } from 'vitest'
import { ctrlChord } from '@/features/terminal/lib/input/terminal-line-keys'

describe('ctrlChord', () => {
  it.each([
    ['c', '\x03'],
    ['C', '\x03'],
    ['[', '\x1b'],
    ['1', null],
    ['', null],
  ])('of %o is %o', (char, bytes) => {
    expect(ctrlChord(char)).toBe(bytes)
  })
})
