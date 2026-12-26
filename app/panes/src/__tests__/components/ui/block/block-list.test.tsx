import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { ListKit } from '@/components/editor/plugins/basic/list-kit'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'

function renderList(element: Record<string, unknown>) {
  const editor = createPlateEditor({
    plugins: [...BasicBlocksKit, ...ListKit],
    value: [{ type: 'p', ...element, indent: 1, children: [{ text: 'list entry' }] }],
  })

  return render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
}

describe('BlockList', () => {
  it('wraps an ordered entry in an ol starting at its listStart', () => {
    renderList({ listStyleType: 'decimal', listStart: 4 })

    const list = screen.getByText('list entry').closest('ol')

    expect(list).not.toBeNull()
    expect(list).toHaveAttribute('start', '4')
    expect(list?.querySelector('li')).toHaveTextContent('list entry')
  })

  it.each([
    ['a bulleted entry', { listStyleType: 'disc' }],
    ['an entry with no list style', {}],
  ])('adds no ol around %s', (_name, element) => {
    renderList(element)

    expect(screen.getByText('list entry').closest('ol')).toBeNull()
  })
})
