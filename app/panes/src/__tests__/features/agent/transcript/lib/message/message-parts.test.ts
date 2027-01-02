import { describe, expect, it } from 'vitest'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import { messageParts } from '@/features/agent/transcript/lib/message/message-parts'

const PREVIEW = 64 * 1024
const paragraphs = (count: number) =>
  Array.from({ length: count }, (_, i) => `Paragraph ${i} ${'with some words '.repeat(30)}`).join(
    '\n\n',
  )
const lines = 'let a = 1\n\n'.repeat(20_000)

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
})
