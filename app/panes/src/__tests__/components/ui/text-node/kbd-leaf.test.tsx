import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicMarksKit } from '@/components/editor/plugins/basic/basic-marks-kit'

it('draws keyboard text as a kbd element', () => {
  const editor = createPlateEditor({
    plugins: BasicMarksKit,
    value: [{ type: 'p', children: [{ text: 'press ' }, { text: 'Enter', kbd: true }] }],
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  expect(screen.getByText('Enter').closest('kbd')).not.toBeNull()
  expect(screen.getByText(/press/).closest('kbd')).toBeNull()
})
