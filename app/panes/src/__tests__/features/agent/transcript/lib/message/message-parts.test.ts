import type { MessagePart } from '@/features/agent/transcript/lib/message/message-part'
import { describe, expect, it } from 'vitest'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import { chatMarkdownToReading } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { messageParts } from '@/features/agent/transcript/lib/message/message-parts'

const PREVIEW = 64 * 1024
const paragraphs = (count: number) =>
  Array.from({ length: count }, (_, i) => `Paragraph ${i} ${'with some words '.repeat(30)}`).join(
    '\n\n',
  )
const lines = 'let a = 1\n\n'.repeat(20_000)

const WORDS = `with some *words* in it ${'and then more '.repeat(15)}on`
const LENGTH = 95_000
const many = (line: (n: number) => string) => {
  const count = Math.ceil(LENGTH / line(1).length)
  return Array.from({ length: count }, (_, n) => line(n)).join('')
}
const nested = (n: number) => `  - below ${n}\n    - deeper ${n}\n`

const asDrawn = (text: string) =>
  chatMarkdownToReading(text).map(({ listRestartPolite: _editing, ...block }) => block as Drawn)

type Drawn = { type?: string; children?: Drawn[]; [field: string]: unknown }

const HELD_BY_ONE = ['blockquote', 'table']

const isHeld = (block: Drawn | undefined) => HELD_BY_ONE.includes(String(block?.type))

const rowsOf = ({ type, children = [] }: Drawn) => (type === 'table' ? children.slice(1) : children)

function joined(blocks: Drawn[], { text, seam }: MessagePart): Drawn[] {
  const above = blocks.at(-1)
  const [below, ...rest] = asDrawn(text)
  const isCut = seam === 'above' || seam === 'both'
  const isOne = isCut && isHeld(below)
  const standsAlone = !above || !below || !isOne
  if (standsAlone) return [...blocks, ...asDrawn(text)]
  const whole = { ...above, children: [...(above.children ?? []), ...rowsOf(below)] }
  return [...blocks.slice(0, -1), whole, ...rest]
}

const drawnOf = (parts: MessagePart[]) => parts.reduce<Drawn[]>(joined, [])

const item = (fields: Partial<TextItem>) =>
  ({ kind: 'text', id: 'm:1', settled: true, text: '', ...fields }) as TextItem

describe('messageParts', () => {
  it('leaves an ordinary message whole', () => {
    expect(messageParts(item({ text: paragraphs(50) }))).toEqual([])
  })

  it('leaves a message that is still coming whole', () => {
    expect(messageParts(item({ text: paragraphs(2000), settled: false }))).toEqual([])
  })

  it('loses nothing of a long one, and cuts between blocks', () => {
    const text = paragraphs(2000)
    const parts = messageParts(item({ text }))
    expect(parts.length).toBeGreaterThan(50)
    expect(parts.map((part) => part.text).join('')).toBe(text)
    expect(parts.every((part) => part.text.startsWith('Paragraph'))).toBe(true)
    expect(new Set(parts.map((part) => part.id)).size).toBe(parts.length)
  })

  it('begins with a part under the own id that holds what the preview showed', () => {
    const [first] = messageParts(item({ text: paragraphs(2000) }))
    expect(first?.id).toBe('m:1')
    expect(first?.text.length).toBeGreaterThanOrEqual(PREVIEW)
  })

  it('knows its last part', () => {
    const parts = messageParts(item({ text: paragraphs(2000) }))
    expect(parts.filter((part) => part.last)).toEqual([parts.at(-1)])
  })

  it.each(['', 'ts'])('cuts a long code block (%j) between its lines', (lang) => {
    const parts = messageParts(item({ text: `Look:\n\n\`\`\`${lang}\n${lines}\`\`\`\n\nDone.` }))
    expect(parts.length).toBeGreaterThan(10)
    const bodies = parts.map((part) => part.text.replace(/```.*\n?/g, ''))
    expect(bodies.join('')).toBe(`Look:\n\n${lines}\nDone.`)
    expect(parts.every((part) => part.text.match(/```/g)?.length === 2)).toBe(true)
    expect(parts.slice(0, 3).map((part) => part.seam)).toEqual(['below', 'both', 'both'])
    expect(parts.at(-1)?.seam).toBe('above')
  })

  it.each([
    ['alone', '', ''],
    ['between others', 'Intro.\n\n', '\n\nEnd *here*.'],
  ])(
    'cuts a paragraph without end %s, and joins its pieces without a gap',
    (_what, above, below) => {
      const text = `${above}${'12:00:01 [info] GET /a_b_c\n'.repeat(20_000).trim()}${below}`
      const parts = messageParts(item({ text }))
      expect(parts.length).toBeGreaterThan(10)
      expect(parts.map((part) => part.text).join('')).toBe(text)
      expect(parts.slice(0, 2).map((part) => part.seam)).toEqual(['below', 'both'])
      expect(parts.at(-1)?.seam).toBe(below ? undefined : 'above')
    },
  )

  it.each([
    ['a drawing', `\`\`\`mermaid\n${lines}\`\`\``],
    ['a code block in a list', `- item\n\n  \`\`\`\n  ${lines.replaceAll('\n', '\n  ')}\`\`\``],
    ['links defined elsewhere', `${paragraphs(2000)}\n\n[1]: https://a.b`],
  ])('does not cut through %s', (_what, text) => {
    expect(messageParts(item({ text }))).toEqual([])
  })

  it.each([
    ['a list', many((n) => `- item ${n} ${WORDS}\n${n % 5 ? '' : nested(n)}`)],
    ['a list right below its title', `Files:\n${many((n) => `* [ ] item ${n} ${WORDS}\n`)}`],
    ['a numbered list', many((n) => `${n + 3}. step ${n} ${WORDS}\n`)],
    ['a list whose numbers are all one', many((n) => `1. step ${n} ${WORDS}\n\n   more ${n}\n\n`)],
    [
      'a list with code at the edge',
      many((n) => `1. step ${n} ${WORDS}\n${n % 9 ? '' : '```\n1. no\n```\n'}`),
    ],
    ['a table', `| A | B |\n| --- | :-: |\n${many((n) => `| ${n} | ${WORDS} \\| |\n`)}`],
    ['a quote', many((n) => `> said ${n} ${WORDS}\n> on\n>\n`)],
  ])('draws %s without end in parts as it would whole', (_what, block) => {
    const text = `Intro.\n\n${block.trim()}\n\nEnd *here*.`
    const parts = messageParts(item({ text }))
    expect(parts.length).toBeGreaterThan(3)
    expect(parts.slice(0, 2).map((part) => part.seam)).toEqual(['below', 'both'])
    expect(drawnOf(parts)).toEqual(asDrawn(text))
  })
})
