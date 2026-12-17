import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { CodeBlockKit } from '@/components/editor/plugins/code-block-kit'

it('draws each code line as a node of its own inside the block', () => {
  const editor = createPlateEditor({
    plugins: CodeBlockKit,
    value: [
      {
        type: 'code_block',
        lang: 'plaintext',
        children: [
          { type: 'code_line', children: [{ text: 'first line' }] },
          { type: 'code_line', children: [{ text: 'second line' }] },
        ],
      },
    ],
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )

  const first = screen.getByText('first line').closest('[data-slate-node="element"]')
  const second = screen.getByText('second line').closest('[data-slate-node="element"]')

  expect(first).not.toBeNull()
  expect(second).not.toBeNull()
  expect(first).not.toBe(second)
})
