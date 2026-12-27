import { describe, expect, it } from 'vitest'
import { textHash } from '@/review/window/load/text-hash'

describe('textHash', () => {
  it('is the same for the same text and another for a text of the same length', () => {
    expect(textHash('-one\n+two\n')).toBe(textHash('-one\n+two\n'))
    expect(textHash('-one\n+two\n')).not.toBe(textHash('-one\n+tow\n'))
  })
})
