import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import { markdownPlugins } from '@/features/editor/markdown/rule/markdown-plugins'

function saved(markdown: string) {
  const editor = createPlateEditor({ plugins: markdownPlugins })
  const api = editor.getApi(MarkdownPlugin).markdown
  return api.serialize({ value: api.deserialize(markdown, { withoutMdx: true }) }).trim()
}

describe('tableMarkdownRules', () => {
  it.each([
    '<span>y</span> z',
    '<kbd> f',
    '</u>x',
    'a<br>b',
    'a <!-- c --> d',
    'a ![i](a.png) b',
    '<br>',
  ])('adds nothing to a cell holding %s, however often it is saved', (cell) => {
    const table = `| ${cell} |\n| - |\n| ${cell} |`

    expect(saved(table)).toBe(table)
    expect(saved(saved(table))).toBe(table)
  })

  it('writes the lines typed into one cell with a line break between them', () => {
    const editor = createPlateEditor({ plugins: markdownPlugins })
    const api = editor.getApi(MarkdownPlugin).markdown
    const line = (text: string) => ({ type: 'p', children: [{ text }] })
    const value = [
      {
        type: 'table',
        children: [{ type: 'tr', children: [{ type: 'th', children: [line('a'), line('b')] }] }],
      },
    ]
    const written = api.serialize({ value }).trim()

    expect(written).toBe('| a<br/>b |\n| - |')
    expect(saved(written)).toBe(written)
  })
})
