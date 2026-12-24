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
})
