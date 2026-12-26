import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicMarksKit } from '@/components/editor/plugins/basic/basic-marks-kit'

it('draws highlighted text as a mark element', () => {
  const editor = createPlateEditor({
    plugins: BasicMarksKit,
    value: [{ type: 'p', children: [{ text: 'plain ' }, { text: 'marked', highlight: true }] }],
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  expect(screen.getByText('marked').closest('mark')).not.toBeNull()
  expect(screen.getByText(/plain/).closest('mark')).toBeNull()
})
