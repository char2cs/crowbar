import { BlockquotePlugin, H1Plugin } from '@platejs/basic-nodes/react'
import { KEYS } from 'platejs'
import { createPlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { insertBlock, setBlockType } from '@/components/ui/block/transforms'

const caretIn = (path: number[]) => ({
  anchor: { path, offset: 0 },
  focus: { path, offset: 0 },
})

function editorWith(children: Array<{ type: string; text: string }>) {
  return createPlateEditor({
    plugins: [H1Plugin, BlockquotePlugin],
    value: children.map(({ type, text }) => ({ type, children: [{ text }] })),
    selection: caretIn([0, 0]),
  })
}

const typesOf = (editor: ReturnType<typeof editorWith>) =>
  editor.children.map((node) => (node as { type: string }).type)

describe('insertBlock', () => {
  it('adds a block of the type after the current one', () => {
    const editor = editorWith([{ type: KEYS.p, text: 'text' }])
    insertBlock(editor, KEYS.h1)
    expect(typesOf(editor)).toEqual([KEYS.p, KEYS.h1])
  })

  it('replaces an empty current block of another type', () => {
    const editor = editorWith([{ type: KEYS.p, text: '' }])
    insertBlock(editor, KEYS.h1)
    expect(typesOf(editor)).toEqual([KEYS.h1])
  })

  it('upsert leaves an empty block that already has the type', () => {
    const editor = editorWith([{ type: KEYS.h1, text: '' }])
    insertBlock(editor, KEYS.h1, { upsert: true })
    expect(typesOf(editor)).toEqual([KEYS.h1])
  })

  it('wraps a paragraph in a quote for a blockquote', () => {
    const editor = editorWith([{ type: KEYS.p, text: 'text' }])
    insertBlock(editor, KEYS.blockquote)
    expect(typesOf(editor)).toEqual([KEYS.p, KEYS.blockquote])
  })
})

describe('setBlockType', () => {
  it.each([
    { name: 'retypes the selected block', type: KEYS.h1, expected: [KEYS.h1] },
    {
      name: 'wraps the selected block in a quote',
      type: KEYS.blockquote,
      expected: [KEYS.blockquote],
    },
  ])('$name', ({ type, expected }) => {
    const editor = editorWith([{ type: KEYS.p, text: 'text' }])
    setBlockType(editor, type)
    expect(typesOf(editor)).toEqual(expected)
  })
})
