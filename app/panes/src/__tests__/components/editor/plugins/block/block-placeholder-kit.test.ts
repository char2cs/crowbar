import { KEYS } from 'platejs'
import { BlockPlaceholderPlugin, createPlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { BlockPlaceholderKit } from '@/components/editor/plugins/block/block-placeholder-kit'

describe('BlockPlaceholderKit', () => {
  const editor = createPlateEditor({ plugins: BlockPlaceholderKit })
  const { placeholders, query } = editor.getOptions(BlockPlaceholderPlugin)

  it('hints the slash menu on paragraphs', () => {
    expect(placeholders?.[KEYS.p]).toBe("Type '/' for commands...")
  })

  it.each([
    [[0], true],
    [[0, 0], false],
  ])('shows the hint at path %j: %s', (path, shown) => {
    expect(query?.({ path } as never)).toBe(shown)
  })
})
