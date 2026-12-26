import { describe, expect, it } from 'vitest'
import {
  MARKDOWN_FONT_SIZE_DEFAULT,
  MARKDOWN_FONT_SIZE_MAX,
  MARKDOWN_FONT_SIZE_MIN,
  normalizeMarkdownFontSize,
} from '@/features/settings/lib/appearance/markdown-font-size'

describe('normalizeMarkdownFontSize', () => {
  it('defaults to the size the stylesheet used to hardcode', () => {
    expect(MARKDOWN_FONT_SIZE_DEFAULT).toBe(16)
  })

  it.each([
    ['an in-range whole pixel value', 18, 18],
    ['a value below the minimum', 2, MARKDOWN_FONT_SIZE_MIN],
    ['a value above the maximum', 999, MARKDOWN_FONT_SIZE_MAX],
    ['a fraction rounded down', 17.4, 17],
    ['a fraction rounded up', 17.6, 18],
    ['a numeric string', '20', 20],
    ['NaN', NaN, MARKDOWN_FONT_SIZE_DEFAULT],
    ['Infinity', Infinity, MARKDOWN_FONT_SIZE_DEFAULT],
    ['null', null, MARKDOWN_FONT_SIZE_DEFAULT],
    ['undefined', undefined, MARKDOWN_FONT_SIZE_DEFAULT],
    ['a non-numeric string', 'huge', MARKDOWN_FONT_SIZE_DEFAULT],
    ['an object', {}, MARKDOWN_FONT_SIZE_DEFAULT],
    ['an array', [], MARKDOWN_FONT_SIZE_DEFAULT],
  ])('normalizes %s', (_name, input, expected) => {
    expect(normalizeMarkdownFontSize(input)).toBe(expected)
  })
})
