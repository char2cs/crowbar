import { describe, expect, it } from 'vitest'
import { parseBlocks } from '@/review/components/markdown/parse-blocks'

describe('parseBlocks', () => {
  it.each([
    {
      name: 'a heading',
      source: '## Title',
      blocks: [{ kind: 'heading', level: 2, text: 'Title' }],
    },
    {
      name: 'paragraph lines joined until a blank line',
      source: 'one\ntwo\n\nthree',
      blocks: [
        { kind: 'paragraph', text: 'one\ntwo' },
        { kind: 'paragraph', text: 'three' },
      ],
    },
    {
      name: 'a fenced code block kept verbatim',
      source: '```ts\nconst a = 1\n```',
      blocks: [{ kind: 'code', text: 'const a = 1' }],
    },
    {
      name: 'an unterminated fence runs to the end',
      source: '```\nopen',
      blocks: [{ kind: 'code', text: 'open' }],
    },
    {
      name: 'a quote without its markers',
      source: '> a\n> b',
      blocks: [{ kind: 'quote', text: 'a\nb' }],
    },
    {
      name: 'an unordered task list',
      source: '- [x] done\n- [ ] todo\n- plain',
      blocks: [
        {
          kind: 'list',
          ordered: false,
          items: [
            { text: 'done', checked: true },
            { text: 'todo', checked: false },
            { text: 'plain', checked: null },
          ],
        },
      ],
    },
    {
      name: 'an ordered list',
      source: '1. a\n2. b',
      blocks: [
        {
          kind: 'list',
          ordered: true,
          items: [
            { text: 'a', checked: null },
            { text: 'b', checked: null },
          ],
        },
      ],
    },
    {
      name: 'a rule between paragraphs',
      source: 'a\n\n---\n\nb',
      blocks: [
        { kind: 'paragraph', text: 'a' },
        { kind: 'rule' },
        { kind: 'paragraph', text: 'b' },
      ],
    },
    {
      name: 'windows line endings',
      source: 'a\r\nb',
      blocks: [{ kind: 'paragraph', text: 'a\nb' }],
    },
    { name: 'nothing', source: '', blocks: [] },
  ])('reads $name', ({ source, blocks }) => {
    expect(parseBlocks(source)).toEqual(blocks)
  })
})
