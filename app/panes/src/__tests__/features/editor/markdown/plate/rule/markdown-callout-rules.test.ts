import { describe, expect, it } from 'vitest'
import {
  parseMarkdown,
  plateValueToMarkdown,
} from '@/features/editor/markdown/plate/source/markdown-serialization'

const parse = (md: string) => parseMarkdown(md).value as unknown as Record<string, unknown>[]

describe('callout markdown rules', () => {
  it.each([
    ['> [!WARNING]\n> careful\n', 'warning'],
    ['> [!tip]\n> lower case\n', 'tip'],
    ['> [!Custom-Kind]\n> body\n', 'custom-kind'],
  ])('reads %j as a %s callout', (md, variant) => {
    const [node] = parse(md)
    expect(node).toMatchObject({ type: 'callout', variant })
  })

  it('keeps the body after the marker, including later paragraphs', () => {
    const [node] = parse('> [!NOTE]\n> **b** x\n>\n> second\n')
    const children = node?.children as { children: unknown[] }[]
    expect(children).toHaveLength(2)
    expect(children[0]?.children).toEqual([{ bold: true, text: 'b' }, { text: ' x' }])
  })

  it('reads a marker without body as an empty callout', () => {
    expect(parse('> [!TIP]\n')[0]).toMatchObject({ type: 'callout', variant: 'tip', children: [] })
  })

  it.each([['> plain quote\n'], ['> text [!NOTE] not first\n'], ['> [!] empty\n']])(
    'leaves %j as a blockquote',
    (md) => {
      expect(parse(md)[0]).toMatchObject({ type: 'blockquote' })
    },
  )

  it('writes a callout back so that it parses as the same callout', () => {
    const md = '> [!WARNING]\n> careful\n'
    const value = parseMarkdown(md).value
    const again = parseMarkdown(plateValueToMarkdown(value)).value
    expect(again).toEqual(value)
  })

  it.each([
    [
      { type: 'callout', variant: '  ', children: [{ type: 'p', children: [{ text: 'hi' }] }] },
      'NOTE',
    ],
    [{ type: 'callout', children: [{ type: 'h1', children: [{ text: 'hi' }] }] }, 'NOTE'],
    [
      { type: 'callout', variant: 'tip', children: [{ type: 'h1', children: [{ text: 'hi' }] }] },
      'TIP',
    ],
  ])('writes %j with the %s marker', (node, marker) => {
    const md = plateValueToMarkdown([node] as never)
    expect(md).toContain(`[!${marker}]`)
    expect(md).toContain('hi')
  })
})
