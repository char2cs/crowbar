import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'

it('draws each paragraph as its own block holding its text', () => {
  const editor = createPlateEditor({
    plugins: BasicBlocksKit,
    value: [
      { type: 'p', children: [{ text: 'first' }] },
      { type: 'p', children: [{ text: 'second' }] },
    ],
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  const first = screen.getByText('first').closest('[data-slate-node="element"]')
  const second = screen.getByText('second').closest('[data-slate-node="element"]')
  expect(first).not.toBeNull()
  expect(second).not.toBeNull()
  expect(first).not.toBe(second)
})
