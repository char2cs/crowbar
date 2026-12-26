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

describe('what follows the first line of a list item', () => {
  const full = (markdown: string) => plateValueToMarkdown(parseMarkdown(markdown).value).trim()
  const cases = [
    '- step\n\n  more',
    '- step\n  ```js\n  a()\n\n    b()\n  ```',
    '- step\n\n  ```\n  x\n  ```',
    '- step\n\n  more\n\n  ```sh\n  ls\n  ```',
    '- a\n  - step\n\n    more\n\n    ```\n    x\n    ```',
    '1. step\n\n   more\n2. next',
    '1. step\n   ```\n   x\n   ```\n2. next',
    '- [ ] step\n\n  more',
    '- step\n\n  **bold** and *it*',
    '- step\n\n  \\# not a heading',
    '- step\n\n  | a |\n  | - |',
    '- # head\n\n  body',
    '- a\n  - b\n\n  after',
    '- a\n  <!-- c -->\n  b',
    '1. [x] a\n\n   more',
    '1. a\n2. [ ]',
    '- [x]',
    '1. [ ] a\n\n   ```\n   x\n   ```\n2. [ ]',
  ]

  it.each(cases)('stays in the item of %j', (markdown) => {
    expect(full(markdown)).toBe(markdown)
    expect(full(full(full(markdown)))).toBe(markdown)
  })

  it.each(cases)('is byte for byte beside typed text in %j', (markdown) => {
    const { value, source } = parseMarkdown(`${markdown}\n`)
    const typed = { type: 'p', children: [{ text: 'typed' }] }

    expect(plateValueToMarkdown(value, source)).toBe(`${markdown}\n`)
    expect(plateValueToMarkdown([...value, typed], source)).toContain(markdown)
  })

  it('keeps the words of both paragraphs editable', () => {
    const [item] = parseMarkdown('- step\n\n  more').value
    const written = (item.children as { text?: string }[]).map((leaf) => leaf.text).join('')

    expect(written).toBe('step\n\nmore')
  })
})

describe('a later paragraph that only looks like it opens a block', () => {
  it.each(['`npm i` then run', '#1 priority', '+1 from me', '~5 minutes'])(
    'stays editable text: %s',
    (line) => {
      const markdown = `- a\n\n  ${line}\n`
      const { value, source } = parseMarkdown(markdown)
      const [item] = value
      const kinds = (item.children as { type?: string }[]).map((child) => child.type)

      expect(kinds).not.toContain('html')
      expect(plateValueToMarkdown(value, source)).toBe(markdown)
      expect(plateValueToMarkdown(value).trim().replace('\\', '')).toBe(markdown.trim())
    },
  )
})
