import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import { markdownPlugins } from '@/features/editor/markdown/rule/markdown-plugins'
import {
  parseMarkdown,
  plateValueToMarkdown,
} from '@/features/editor/markdown/source/markdown-serialization'

const roundTrip = (md: string) => plateValueToMarkdown(parseMarkdown(md).value)

describe('raw HTML block preservation', () => {
  it.each([
    [
      'a centered README header block',
      `<div align="center">
  <img src="public/logo.png" alt="Athas" width="120" />
  <h1>Athas</h1>
  <p>A lightweight editor with <a href="https://tauri.app/">Tauri</a>.</p>
</div>
`,
    ],
    ['normal markdown (no false HTML capture)', '# Heading\n\nA paragraph with **bold**.\n'],
  ])('round-trips %s byte-exact', (_label, md) => {
    expect(roundTrip(md).trim()).toBe(md.trim())
  })

  it('does not escape angle brackets or spaces', () => {
    const out = roundTrip('<div class="x">\n  <span>hi</span>\n</div>\n')
    expect(out).not.toContain('\\<')
    expect(out).not.toContain('&#x20;')
    expect(out).toContain('<div class="x">')
    expect(out).toContain('<span>hi</span>')
  })

  it('preserves a self-closing HTML comment / details block', () => {
    const md = `<details>
<summary>Click</summary>

Hidden content.

</details>
`
    const out = roundTrip(md)
    expect(out).toContain('<details>')
    expect(out).toContain('<summary>Click</summary>')
    expect(out).toContain('</details>')
    expect(out).not.toContain('\\<')
  })

  it('is a fixed point: a second pass changes nothing', () => {
    const md = `<div align="center"><img src="a.png" /></div>\n\n# After\n`
    const once = roundTrip(md)
    expect(roundTrip(once)).toBe(once)
  })
})

describe('html written inside a line', () => {
  const load = (markdown: string) => {
    const api = createPlateEditor({ plugins: markdownPlugins }).getApi(MarkdownPlugin).markdown
    return api.deserialize(markdown, { withoutMdx: true })
  }

  const write = (value: ReturnType<typeof load>) =>
    createPlateEditor({ plugins: markdownPlugins })
      .getApi(MarkdownPlugin)
      .markdown.serialize({ value })
      .trim()

  it.each([
    'a <br> b',
    '<span>y</span> z',
    '[a](http://x.y) z',
    'x <kbd> f',
    '- a <br> b',
    '# a <br> b',
  ])('keeps %s when the editor tidies the line after an edit', (markdown) => {
    const editor = createPlateEditor({ plugins: markdownPlugins, value: load(markdown) })
    editor.tf.normalize({ force: true })

    expect(write(editor.children as ReturnType<typeof load>)).toBe(markdown)
  })

  it.each(['x\n<br>', 'x\n<span>y</span>', 'x\n</kbd> y', '> x\n> <br>'])(
    'keeps the line break before the tag in %j',
    (markdown) => {
      expect(write(load(markdown))).toBe(markdown)
      expect(write(load(write(load(markdown))))).toBe(markdown)
    },
  )

  it.each(['x  \n<br>', 'x\\\n<br>'])('adds no backslash to the text of %j', (markdown) => {
    expect(write(load(markdown))).toBe('x\\\n<br>')
    expect(write(load(write(load(markdown))))).toBe('x\\\n<br>')
  })
})
