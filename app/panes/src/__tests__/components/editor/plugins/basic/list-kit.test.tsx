import { render, screen } from '@testing-library/react'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'
import { ListKit } from '@/components/editor/plugins/basic/list-kit'

function Harness({ listStyleType }: { listStyleType: string }) {
  const editor = usePlateEditor(
    {
      plugins: [...BasicBlocksKit, ...ListKit],
      value: [{ type: 'p', indent: 1, listStyleType, children: [{ text: 'item' }] }],
    },
    [],
  )
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

describe('ListKit', () => {
  it('exposes a bulleted paragraph as a list item', () => {
    render(<Harness listStyleType="disc" />)
    expect(screen.getAllByRole('listitem')).toHaveLength(1)
  })
})
