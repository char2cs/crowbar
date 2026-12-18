import { createPlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { BlockSelectionKit } from '@/components/editor/plugins/block/block-selection-kit'

describe('BlockSelectionKit', () => {
  it('select-all on an empty selection takes the whole document', () => {
    const editor = createPlateEditor({
      plugins: BlockSelectionKit,
      value: [
        { type: 'p', children: [{ text: 'one' }] },
        { type: 'p', children: [{ text: 'two' }] },
      ],
    })
    editor.tf.selectAll()
    expect(editor.selection).not.toBeNull()
    expect(editor.api.string(editor.selection!)).toBe('onetwo')
  })
})
