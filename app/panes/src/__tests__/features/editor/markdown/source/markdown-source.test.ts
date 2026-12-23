import type { Descendant, Value } from 'platejs'
import { describe, expect, it } from 'vitest'
import {
  createNodeKeys,
  serializeOverSource as serialize,
  type MarkdownSource,
} from '@/features/editor/markdown/source/markdown-source'

const keys = createNodeKeys()
const { keyOf } = keys
const serializeOverSource = (
  value: Value,
  source: MarkdownSource,
  render: (nodes: Descendant[]) => string,
) => serialize(value, source, render, keys)

const para = (text: string, extra: Record<string, unknown> = {}): Descendant => ({
  type: 'p',
  children: [{ text }],
  ...extra,
})

const render = (nodes: Descendant[]): string =>
  nodes.map((node) => (node as { children: { text: string }[] }).children[0]?.text).join('\n\n') +
  '\n'

function blockOf(
  node: Descendant,
  [start, end]: [number, number],
): MarkdownSource['blocks'][number] {
  return { start, end, keys: [keyOf(node)] }
}

function sourceOf(text: string, nodes: Descendant[], ranges: [number, number][]): MarkdownSource {
  return { text, blocks: ranges.map((range, index) => blockOf(nodes[index] as Descendant, range)) }
}

describe('createNodeKeys', () => {
  it('ignores ids and key order', () => {
    const a = { type: 'p', id: '1', children: [{ text: 'x', bold: true }] }
    const b = { children: [{ bold: true, text: 'x' }], type: 'p', id: '2' }
    expect(keyOf(a as Descendant)).toBe(keyOf(b as Descendant))
  })

  it('differs when content differs', () => {
    expect(keyOf(para('a'))).not.toBe(keyOf(para('b')))
  })
})

describe('serializeOverSource', () => {
  const nodes = [para('one'), para('two'), para('three')]
  const text = 'one\n\n\ntwo\n\nthree\n'
  const source = sourceOf(text, nodes, [
    [0, 3],
    [6, 9],
    [11, 16],
  ])

  it.each([
    ['reproduces untouched source byte for byte', nodes, text],
    ['reserializes only a changed block', [nodes[0], para('2'), nodes[2]], 'one\n\n2\n\nthree\n'],
    [
      'serializes an inserted block between kept blocks',
      [nodes[0], para('new'), nodes[1], nodes[2]],
      'one\n\nnew\n\ntwo\n\nthree\n',
    ],
    ['drops a deleted block', [nodes[0], nodes[2]], 'one\n\nthree\n'],
    ['ignores empty paragraphs the editor adds', [...nodes, para('')], text],
    ['serializes everything fresh when no block survives', [para('x')], 'x\n'],
  ])('%s', (_, edited, expected) => {
    expect(serializeOverSource(edited as Value, source, render)).toBe(expected)
  })

  it('keeps CRLF line endings for new blocks', () => {
    const crlf = sourceOf('one\r\n', [nodes[0] as Descendant], [[0, 3]])
    const edited = [nodes[0], para('two')] as Value
    expect(serializeOverSource(edited, crlf, render)).toBe('one\r\n\r\ntwo\r\n')
  })

  it('returns an empty string for an empty value and empty source', () => {
    expect(serializeOverSource([] as unknown as Value, { text: '', blocks: [] }, render)).toBe('')
  })

  it('reserializes a whole list instead of splitting it around an edited item', () => {
    const items = ['a', 'b', 'c'].map((t) => para(t, { listStyleType: 'disc' }))
    const listSource = sourceOf('- a\n- b\n- c\n', items, [
      [0, 3],
      [4, 7],
      [8, 11],
    ])
    const edited = [items[0], para('B', { listStyleType: 'disc' }), items[2]] as Value
    const asList = (n: Descendant[]) =>
      n
        .map((item) => `- ${(item as { children: { text: string }[] }).children[0]?.text}`)
        .join('\n')
    expect(serializeOverSource(edited, listSource, asList)).toBe('- a\n- B\n- c\n')
  })
})
