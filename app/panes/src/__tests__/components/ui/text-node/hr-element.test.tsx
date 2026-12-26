import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'

it('draws a thematic break as a separator between the paragraphs around it', () => {
  const editor = createPlateEditor({
    plugins: BasicBlocksKit,
    value: [
      { type: 'p', children: [{ text: 'above' }] },
      { type: 'hr', children: [{ text: '' }] },
      { type: 'p', children: [{ text: 'below' }] },
    ],
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  const rule = screen.getByRole('separator')
  expect(screen.getByText('above').compareDocumentPosition(rule)).toBe(
    Node.DOCUMENT_POSITION_FOLLOWING,
  )
  expect(rule.compareDocumentPosition(screen.getByText('below'))).toBe(
    Node.DOCUMENT_POSITION_FOLLOWING,
  )
})
