import { describe, expect, it } from 'vitest'
import { createMarkdownCodec } from '@/features/editor/markdown/plate/markdown-codec'
import { markdownPlugins } from '@/features/editor/markdown/plate/markdown-plugins'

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

  it('serializes an unedited value back to the exact source', () => {
    const md = '# Title\n\n\n\nbody   with  spacing\n'
    const { value, source } = codec.parse(md)
    expect(codec.toMarkdown(value, source)).toBe(md)
  })

  it('rewrites only the edited block when a source is given', () => {
    const md = '# Title\n\n*   keep\n\nbody\n'
    const { value, source } = codec.parse(md)
    const edited = value.map((node, index) =>
      index === 0 ? { ...node, children: [{ text: 'Changed' }] } : node,
    )
    expect(codec.toMarkdown(edited, source)).toBe('# Changed\n\n*   keep\n\nbody\n')
  })

  it('serializes without a source using the canonical form', () => {
    const { value } = codec.parse('Hello **world**\n')
    expect(codec.toMarkdown(value).trim()).toBe('Hello **world**')
  })
})
