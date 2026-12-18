import type { Value } from 'platejs'
import { describe, expect, it } from 'vitest'
import { createMarkdownCodec } from '@/features/editor/markdown/plate/source/markdown-codec'
import { markdownPlugins } from '@/features/editor/markdown/plate/rule/markdown-plugins'

const codec = createMarkdownCodec(markdownPlugins)

describe('createMarkdownCodec', () => {
  it('parses blocks and records their source ranges', () => {
    const { value, source } = codec.parse('# Title\n\nbody\n')
    expect(value).toHaveLength(2)
    expect(source.text).toBe('# Title\n\nbody\n')
    expect(source.blocks.map(({ start, end }) => [start, end])).toEqual([
      [0, 7],
      [9, 13],
    ])
    expect(source.blocks.every((block) => block.keys.length === 1)).toBe(true)
  })

  it('converts markdown to a plate value without a source map', () => {
    expect(codec.toValue('hello')).toMatchObject([{ type: 'p' }])
  })

  it.each([
    [
      'serializes an unedited value back to the exact source',
      '# Title\n\n\n\nbody   with  spacing\n',
      (value: Value) => value,
      '# Title\n\n\n\nbody   with  spacing\n',
    ],
    [
      'rewrites only the edited block when a source is given',
      '# Title\n\n*   keep\n\nbody\n',
      (value: Value) =>
        value.map((node, index) =>
          index === 0 ? { ...node, children: [{ text: 'Changed' }] } : node,
        ),
      '# Changed\n\n*   keep\n\nbody\n',
    ],
  ])('%s', (_, md, edit, expected) => {
    const { value, source } = codec.parse(md)
    expect(codec.toMarkdown(edit(value), source)).toBe(expected)
  })

  it('serializes without a source using the canonical form', () => {
    const { value } = codec.parse('Hello **world**\n')
    expect(codec.toMarkdown(value).trim()).toBe('Hello **world**')
  })
})
