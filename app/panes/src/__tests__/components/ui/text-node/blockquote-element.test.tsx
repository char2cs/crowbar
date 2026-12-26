import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'

it('draws a quote as a blockquote holding its text', () => {
  const editor = createPlateEditor({
    plugins: BasicBlocksKit,
    value: [{ type: 'blockquote', children: [{ text: 'quoted line' }] }],
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  expect(screen.getByText('quoted line').closest('blockquote')).not.toBeNull()
})
