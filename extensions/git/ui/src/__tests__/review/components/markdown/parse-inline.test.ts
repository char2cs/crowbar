import { describe, expect, it } from 'vitest'
import { parseInline } from '@/review/components/markdown/parse-inline'

describe('parseInline', () => {
  it.each([
    { source: 'plain', nodes: [{ kind: 'text', text: 'plain' }] },
    {
      source: 'a `b` c',
      nodes: [
        { kind: 'text', text: 'a ' },
        { kind: 'code', text: 'b' },
        { kind: 'text', text: ' c' },
      ],
    },
    { source: '**bold**', nodes: [{ kind: 'strong', text: 'bold' }] },
    {
      source: '*soft* and _soft_',
      nodes: [
        { kind: 'emphasis', text: 'soft' },
        { kind: 'text', text: ' and ' },
        { kind: 'emphasis', text: 'soft' },
      ],
    },
    { source: '~~gone~~', nodes: [{ kind: 'strike', text: 'gone' }] },
    {
      source: '[docs](https://example.test/a)',
      nodes: [{ kind: 'link', text: 'docs', href: 'https://example.test/a' }],
    },
    { source: '[x](javascript:alert)', nodes: [{ kind: 'text', text: 'x' }] },
    { source: '', nodes: [] },
  ])('parses "$source"', ({ source, nodes }) => {
    expect(parseInline(source)).toEqual(nodes)
  })
})
