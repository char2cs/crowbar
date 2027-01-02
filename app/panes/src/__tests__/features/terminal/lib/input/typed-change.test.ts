import { describe, expect, it } from 'vitest'
import { typedChange } from '@/features/terminal/lib/input/typed-change'

describe('typedChange', () => {
  it.each([
    ['typed on', 'ab', 'abc', 0, 'c'],
    ['deleted', 'abc', 'a', 2, ''],
    ['rewritten from the first difference', 'teh ', 'the ', 3, 'he '],
    ['an emoji of several code points counted once', 'a👨‍👩‍👧', 'a', 1, ''],
    ['an accent over a letter', 'cafe', 'café', 1, 'é'],
    ['left alone', 'same', 'same', 0, ''],
  ])('sees what was %s', (_case, before, after, erased, added) => {
    expect(typedChange(before, after)).toEqual({ erased, added })
  })
})
