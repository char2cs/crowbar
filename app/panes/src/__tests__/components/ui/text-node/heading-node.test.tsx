import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'

describe('heading elements', () => {
  it.each(['h1', 'h2', 'h3', 'h4', 'h5', 'h6'])('draws a %s node as that heading tag', (type) => {
    const editor = createPlateEditor({
      plugins: BasicBlocksKit,
      value: [{ type, children: [{ text: `title ${type}` }] }],
    })
    render(
      <Plate editor={editor}>
        <PlateContent />
      </Plate>,
    )

    const heading = screen.getByText(`title ${type}`).closest(type)

    expect(heading).not.toBeNull()
  })
})
