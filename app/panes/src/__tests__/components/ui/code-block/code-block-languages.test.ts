import { describe, expect, it } from 'vitest'
import { getCodeBlockLanguageLabel } from '@/components/ui/code-block/code-block-languages'

describe('getCodeBlockLanguageLabel', () => {
  it.each([
    ['typescript', 'TypeScript'],
    ['  python  ', 'Python'],
    ['unknown-lang', 'unknown-lang'],
    ['', null],
    ['   ', null],
    [null, null],
    [undefined, null],
  ])('maps %j to %j', (lang, expected) => {
    expect(getCodeBlockLanguageLabel(lang)).toBe(expected)
  })
})
