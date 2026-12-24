import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import {
  markMarkdownRules,
  remarkHtmlMarks,
} from '@/features/editor/markdown/rule/markdown-mark-rules'

const plugins = [
  MarkdownPlugin.configure({
    options: { rules: markMarkdownRules, remarkPlugins: [remarkHtmlMarks] },
  }),
]

function written(children: { text: string; [mark: string]: unknown }[]) {
  const editor = createPlateEditor({ plugins, value: [{ type: 'p', children }] })
  return editor.getApi(MarkdownPlugin).markdown.serialize().trim()
}

function read(markdown: string) {
  const editor = createPlateEditor({ plugins })
  const [block] = editor.getApi(MarkdownPlugin).markdown.deserialize(markdown, { withoutMdx: true })
  return (block as { children: unknown[] }).children
}

describe('markMarkdownRules', () => {
  it.each([
    ['highlight', '<mark>x</mark>'],
    ['subscript', '<sub>x</sub>'],
    ['superscript', '<sup>x</sup>'],
    ['underline', '<u>x</u>'],
    ['kbd', '<kbd>x</kbd>'],
  ])('writes %s text out as html', (mark, expected) => {
    expect(written([{ text: 'x', [mark]: true }])).toBe(expected)
  })

  it.each([
    [{ highlight: true, underline: true }, '<mark><u>x</u></mark>'],
    [{ kbd: true, code: true }, '<kbd>`x`</kbd>'],
    [{ underline: true, bold: true }, '**<u>x</u>**'],
  ])('keeps every mark of %o', (marks, expected) => {
    expect(written([{ text: 'x', ...marks }])).toBe(expected)
  })

  it('keeps an inner mark that starts after the outer one', () => {
    const children = [
      { text: 'a', underline: true },
      { text: 'b', underline: true, bold: true },
    ]

    expect(written(children)).toBe('<u>a**b**</u>')
  })

  it('keeps neighbouring texts with different html marks apart', () => {
    const children = [
      { text: 'a', underline: true },
      { text: 'b', highlight: true },
    ]

    expect(written(children)).toBe('<u>a</u><mark>b</mark>')
  })

  it('escapes markdown characters inside an html mark', () => {
    expect(written([{ text: 'a*b*', underline: true }])).toBe('<u>a\\*b\\*</u>')
  })

  it.each([
    ['highlight', '<mark>x</mark>'],
    ['subscript', '<sub>x</sub>'],
    ['superscript', '<sup>x</sup>'],
    ['underline', '<u>x</u>'],
    ['kbd', '<kbd>x</kbd>'],
  ])('reads %s text back from its html', (mark, html) => {
    expect(read(`a ${html} b`)).toEqual([
      { text: 'a ' },
      { text: 'x', [mark]: true },
      { text: ' b' },
    ])
  })

  it('reads nested html marks back', () => {
    expect(read('<mark><u>x</u></mark>')).toEqual([{ text: 'x', highlight: true, underline: true }])
  })
})
