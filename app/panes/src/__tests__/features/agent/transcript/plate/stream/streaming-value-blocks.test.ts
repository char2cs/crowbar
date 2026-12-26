import { describe, expect, it } from 'vitest'
import { createPlateEditor } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import {
  stableBlockCount,
  trailingTextDivergence,
} from '@/features/agent/transcript/plate/stream/streaming-value-blocks'
import { applyStreamedValue } from '@/features/agent/transcript/plate/stream/streaming-value-patch'

const p = (text: string, extra: Record<string, unknown> = {}) => ({
  type: 'p',
  id: 'irrelevant',
  children: [{ text, ...extra }],
})

const block = (type: string, ...children: Record<string, unknown>[]) => ({ type, children })

describe('stableBlockCount', () => {
  it.each([
    ['the full length when every block matches', [p('one'), p('two')], [p('one'), p('two')], 2],
    [
      'the count before the first block that differs',
      [p('one'), p('two')],
      [p('one'), p('two, growing')],
      1,
    ],
    [
      'the full length though a fresh reparse mints a new id for every block',
      [{ type: 'p', id: 'a1', children: [{ text: 'same' }] }],
      [{ type: 'p', id: 'a2', children: [{ text: 'same' }] }],
      1,
    ],
    ['0 when nothing is in common', [p('a')], [p('b'), p('c')], 0],
    ['no more than the shorter array', [p('a'), p('b')], [p('a')], 1],
  ])('is %s', (_, prev, next, count) => {
    expect(stableBlockCount(prev, next)).toBe(count)
  })

  it('leaves the document agreeing with a fresh parse, list numbering aside', () => {
    const markdown = Array.from({ length: 10 }, (_, i) => `${i + 1}. item ${i} body text`).join(
      '\n',
    )
    const tokens = markdown.match(/\s*\S+/g) ?? []
    const editor = createPlateEditor({
      plugins: chatComposerPlugins,
      value: chatMarkdownToValue(tokens.slice(0, 2).join('')),
    })
    for (let i = 4; i <= tokens.length; i += 2) {
      applyStreamedValue(editor, chatMarkdownToValue(tokens.slice(0, i).join('')))
    }

    const parsed = chatMarkdownToValue(markdown)
    expect(stableBlockCount(editor.children as never, parsed)).toBe(parsed.length)
  })
})

describe('trailingTextDivergence', () => {
  it.each([
    [
      'is a pure append (keep = the whole of prev) for a plain growing paragraph',
      { text: 'Building a' },
      { text: 'Building a CLI' },
      { keep: 'Building a'.length, replacement: ' CLI' },
    ],
    [
      'is a pure append walking down through unchanged wrapper elements',
      block('p', { text: 'partial' }),
      block('p', { text: 'partial text' }),
      { keep: 7, replacement: ' text' },
    ],
    [
      'keeps the shared prefix and reports only the diverging tail when wording changes partway through',
      block('p', { text: 'The cat sat on the mat' }),
      block('p', { text: 'The cat sat on the rug' }),
      { keep: 'The cat sat on the '.length, replacement: 'rug' },
    ],
    [
      'reports keep: 0 when nothing at all is shared, rather than refusing structurally',
      block('p', { text: 'hello' }),
      block('p', { text: 'goodbye' }),
      { keep: 0, replacement: 'goodbye' },
    ],
    [
      'reports an empty replacement when reconciliation only shortens the tail',
      block('p', { text: 'hello world' }),
      block('p', { text: 'hello' }),
      { keep: 5, replacement: '' },
    ],
    [
      'returns null when a mark changed rather than the text growing or reconciling',
      block('p', { text: 'run make', code: true }),
      block('p', { text: 'run make' }),
      null,
    ],
    [
      'returns null when a non-trailing leaf changed',
      block('p', { text: 'a' }, { text: 'b' }),
      block('p', { text: 'A' }, { text: 'b' }),
      null,
    ],
    [
      'recurses into the last child when only the final inline run changed',
      block('p', { text: 'see ' }, { text: 'bold', bold: true }),
      block('p', { text: 'see ' }, { text: 'bolder', bold: true }),
      { keep: 4, replacement: 'er' },
    ],
    [
      'returns null when the child count changed (a new inline run started)',
      block('p', { text: 'see ' }),
      block('p', { text: 'see ' }, { text: 'bold', bold: true }),
      null,
    ],
    [
      'returns null when the block type changed',
      block('p', { text: 'x' }),
      block('h1', { text: 'x' }),
      null,
    ],
    [
      'keeps everything and replaces nothing for two identical blocks',
      p('same'),
      p('same'),
      { keep: 4, replacement: '' },
    ],
    [
      'ignores id when comparing element props',
      { type: 'p', id: 'a1', children: [{ text: 'grow' }] },
      { type: 'p', id: 'a2', children: [{ text: 'growing' }] },
      { keep: 4, replacement: 'ing' },
    ],
  ])('%s', (_, prev, next, divergence) => {
    expect(trailingTextDivergence(prev, next)).toEqual(divergence)
  })
})
