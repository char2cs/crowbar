import { SlashPlugin } from '@platejs/slash-command/react'
import { createPlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { SlashKit } from '@/components/editor/plugins/block/slash-kit'
import { CodeBlockPlugin } from '@platejs/code-block/react'

describe('SlashKit', () => {
  it.each([
    { name: 'opens the slash menu in a paragraph', type: 'p', triggers: true },
    { name: 'stays closed inside a code block', type: 'code_block', triggers: false },
  ])('$name', ({ type, triggers }) => {
    const editor = createPlateEditor({
      plugins: [CodeBlockPlugin, ...SlashKit],
      value: [{ type, children: [{ type: 'code_line', children: [{ text: '' }] }] }],
      selection: { anchor: { path: [0, 0, 0], offset: 0 }, focus: { path: [0, 0, 0], offset: 0 } },
    })
    const { triggerQuery } = editor.getOptions(SlashPlugin)
    expect(triggerQuery?.(editor)).toBe(triggers)
  })
})
