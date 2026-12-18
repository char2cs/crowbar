import { describe, expect, it } from 'vitest'
import {
  parseMarkdown,
  plateValueToMarkdown,
} from '@/features/editor/markdown/plate/source/markdown-serialization'

describe('soft break markdown rules', () => {
  it('reads a line break inside a paragraph as a soft break leaf', () => {
    const [paragraph] = parseMarkdown('a\nb\n').value as unknown as { children: unknown[] }[]
    expect(paragraph?.children).toEqual([
      { text: 'a' },
      { text: '\n', softBreak: true },
      { text: 'b' },
    ])
  })

  it('reads a single line without soft breaks', () => {
    const [paragraph] = parseMarkdown('only\n').value as unknown as { children: unknown[] }[]
    expect(paragraph?.children).toEqual([{ text: 'only' }])
  })

  it.each([['a\nb\n'], ['a\nb\nc\n'], ['first line\nsecond *line*\n']])(
    'writes %j back unchanged',
    (md) => {
      expect(plateValueToMarkdown(parseMarkdown(md).value)).toBe(md)
    },
  )

  it('writes a soft break typed in the editor as a newline', () => {
    const value = [
      { type: 'p', children: [{ text: 'a' }, { text: '\n', softBreak: true }, { text: 'b' }] },
    ]
    expect(plateValueToMarkdown(value as never)).toBe('a\nb\n')
  })
})
