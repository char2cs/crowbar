import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import { markdownPlugins } from '@/features/editor/markdown/rule/markdown-plugins'
import {
  parseMarkdown,
  plateValueToMarkdown,
} from '@/features/editor/markdown/source/markdown-serialization'

function saved(markdown: string) {
  const editor = createPlateEditor({ plugins: markdownPlugins })
  const api = editor.getApi(MarkdownPlugin).markdown
  return api.serialize({ value: api.deserialize(markdown, { withoutMdx: true }) }).trim()
}

describe('remarkListItemBlocks', () => {
  it.each([
    '- <div>hello</div>',
    '1. <p>hello</p>',
    '- <u>\n  hello\n  </u>',
    '- a\n- </u>',
    '- <!-- note -->',
  ])('keeps the html that opens a list item: %s', (markdown) => {
    expect(saved(markdown)).toBe(markdown)
  })

  it.each([
    '- [^1]: z',
    '- # h',
    '1. # h\n2. b',
    '- > q\n  > r',
    '- - a\n  - b\n- c',
    '- ![i](a.png)',
    '- ![i](a.png) tail',
    '- a ![i](a.png)',
    '- [x]: http://a.b',
    '[x]: http://a.b',
    'a[x]\n\n[x]: http://a.b',
    'see ![i][p] here\n\n[p]: a.png',
  ])('keeps the source of what the editor cannot show: %j', (markdown) => {
    expect(saved(markdown)).toBe(markdown)
    expect(saved(saved(markdown))).toBe(markdown)
  })
})

describe('what an edit or a paste writes', () => {
  const full = (markdown: string) => plateValueToMarkdown(parseMarkdown(markdown).value).trim()

  it.each(['- [ ] ![a](x.png)', '- [x] ![a](x.png)', '- [ ] **![a](x.png)** c'])(
    'keeps one checkbox in %j',
    (markdown) => {
      expect(full(markdown)).toBe(markdown)
      expect(full(full(full(markdown)))).toBe(markdown)
    },
  )

  it.each([
    '<!-- c -->',
    'a <!-- c --> b',
    '- a <!-- c -->',
    '| <!-- c --> |\n| - |',
    '<!--\nc\n-->\n\n# T',
    '{/* c */}',
    'a {/* c */} b',
  ])('keeps the comment of pasted %j', (markdown) => {
    const editor = createPlateEditor({ plugins: markdownPlugins })
    editor.tf.select({ path: [0, 0], offset: 0 })
    const data = { getData: (type: string) => (type === 'text/plain' ? markdown : ''), files: [] }
    editor.tf.insertData(data as unknown as DataTransfer)
    const written = plateValueToMarkdown(editor.children).trim().replace('\u200b\n\n', '')

    expect(written).toBe(markdown)
    expect(full(full(written))).toBe(markdown)
  })
})

describe('what opens or follows in a list item stays in it', () => {
  const full = (markdown: string) => plateValueToMarkdown(parseMarkdown(markdown).value).trim()

  it.each([
    '- ```js\n  a()\n  ```',
    '- $$\n  x\n  $$',
    '- | a |\n  | - |\n  | b |',
    '- a\n\n  ![i](b.png)',
    '- **![a](x.png)** c',
    '- a\n  - b\n\n  ![i](c.png)',
    '- a\n\n  ![i](c.png)\n  - b',
    '- [ ] ```\n  x\n\n  ![i](b.png)',
  ])('writes %j back as it was, beside typed text', (markdown) => {
    expect(full(full(full(markdown)))).toBe(markdown)
    const typed = { type: 'p', children: [{ text: 'typed' }] }
    const value = [...parseMarkdown(markdown).value, typed]
    expect(plateValueToMarkdown(value).trim()).toBe(`${markdown}\n\ntyped`)
  })
})

describe('the marker in front of what a list item holds', () => {
  const full = (markdown: string) => plateValueToMarkdown(parseMarkdown(markdown).value).trim()

  it.each([
    '- # ![a](x.png) t',
    '- > ![a](x.png)',
    '- > see ![a](x.png)\n  > second line',
    '- a\n  <!-- c -->',
    '- a\n\n  <!-- c -->',
    '1. [ ] t',
    '1. [x] t\n2. [ ] u',
    '1. [ ] ![a](x.png)',
  ])('stays in %j', (markdown) => {
    expect(full(markdown)).toBe(markdown)
    expect(full(full(full(markdown)))).toBe(markdown)
  })
})
