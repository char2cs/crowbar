import { createPlateEditor } from 'platejs/react'
import { MarkdownPlugin } from '@platejs/markdown'
import { describe, expect, it } from 'vitest'
import { markMarkdownRules } from '@/features/editor/markdown/rule/markdown-mark-rules'

const plugins = [MarkdownPlugin.configure({ options: { rules: markMarkdownRules } })]

describe('markMarkdownRules', () => {
  it.each([
    ['highlight', '<mark>x</mark>'],
    ['subscript', '<sub>x</sub>'],
    ['superscript', '<sup>x</sup>'],
    ['underline', '<u>x</u>'],
    ['kbd', '<kbd>x</kbd>'],
  ])('writes %s text out as html', (mark, written) => {
    const value = [{ type: 'p', children: [{ text: 'x', [mark]: true }] }]
    const editor = createPlateEditor({ plugins, value })

    expect(editor.getApi(MarkdownPlugin).markdown.serialize().trim()).toBe(written)
  })
})
