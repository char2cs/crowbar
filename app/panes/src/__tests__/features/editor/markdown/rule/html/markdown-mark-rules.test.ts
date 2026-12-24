import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import {
  markMarkdownRules,
  remarkHtmlMarks,
} from '@/features/editor/markdown/rule/html/markdown-mark-rules'
import { markdownPlugins } from '@/features/editor/markdown/rule/markdown-plugins'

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

function saved(markdown: string) {
  const editor = createPlateEditor({ plugins: markdownPlugins })
  const api = editor.getApi(MarkdownPlugin).markdown
  return api.serialize({ value: api.deserialize(markdown, { withoutMdx: true }) }).trim()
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
    [{ underline: true, bold: true }, '<u>**x**</u>'],
  ])('keeps every mark of %o', (marks, expected) => {
    expect(written([{ text: 'x', ...marks }])).toBe(expected)
  })

  it('writes the tag outside emphasis, so the letters around it stay as typed', () => {
    const children = [{ text: 'a' }, { text: 'b', underline: true, bold: true }, { text: 'c' }]

    expect(written(children)).toBe('a<u>**b**</u>c')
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

  it.each([
    ['underline', 'Use `<u>` to open and </u> to close.'],
    ['highlight', '`<mark>` some words </mark> end'],
    ['underline', '\\<u>x</u> tail'],
    ['kbd', 'a <kbd><img src="k.png"></kbd> b'],
    ['superscript', 'see<sup><a href="#f1">1</a></sup> here'],
    ['superscript', 'see<sup>[1](http://x)</sup> here'],
    ['subscript', 'x<sub>a<br>b</sub> y'],
    ['highlight', '<mark>![i](u)</mark>'],
  ])('leaves tags that do not wrap plain text as they are: %s in %s', (mark, markdown) => {
    expect(read(markdown)).not.toContainEqual(expect.objectContaining({ [mark]: true }))
  })

  it.each([
    ['kbd', 'Use `<kbd>` then press </kbd> now'],
    ['subscript', '`<sub>` x </sub>'],
  ])('does not open a %s mark from inline code: %s', (mark, markdown) => {
    expect(read(markdown)).not.toContainEqual(expect.objectContaining({ [mark]: true }))
  })

  it('keeps an escaped tag as the text of the mark around it', () => {
    expect(read('<u>&lt;u&gt;</u>')).toEqual([{ text: '<u>', underline: true }])
  })

  it('reads nested html marks back', () => {
    expect(read('<mark><u>x</u></mark>')).toEqual([{ text: 'x', highlight: true, underline: true }])
  })

  it.each([
    '<sup>2<sup>n</sup></sup>',
    '<sub>a<sub>b</sub></sub>',
    '<kbd><kbd>Ctrl</kbd>+<kbd>C</kbd></kbd>',
  ])('keeps the nesting of %s', (markdown) => {
    expect(saved(markdown)).toBe(markdown)
    expect(saved(saved(markdown))).toBe(markdown)
  })
})
