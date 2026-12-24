import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import { markdownPlugins } from '@/features/editor/markdown/rule/markdown-plugins'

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
    ['- ```js\n  a()\n  ```', '-\n\n```js\na()\n```'],
    ['- $$\n  x\n  $$', '-\n\n$$\nx\n$$'],
    ['- | a |\n  |---|\n  | b |', '-\n\n| a |\n| - |\n| b |'],
  ])('keeps the block that opens a list item: %s', (markdown, written) => {
    expect(saved(markdown)).toBe(written)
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
