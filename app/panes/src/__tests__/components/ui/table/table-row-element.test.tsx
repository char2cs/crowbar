import { fireEvent, screen } from '@testing-library/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'

describe('TableRowElement', () => {
  it.each([
    [false, 2],
    [true, 0],
  ])('with readOnly=%s offers %i row select handles', (readOnly, count) => {
    renderTable({ readOnly })

    expect(screen.queryAllByRole('button', { name: 'Select row' })).toHaveLength(count)
  })

  it('selects the row its handle belongs to', () => {
    let editor: PlateEditor | undefined
    renderTable({ onEditor: (instance) => (editor = instance) })

    fireEvent.click(screen.getAllByRole('button', { name: 'Select row' })[1] as HTMLElement)

    expect(editor?.selection?.anchor.path.slice(0, 2)).toEqual([0, 1])
    expect(editor?.selection?.focus.path.slice(0, 2)).toEqual([0, 1])
  })

  it('renders every row as a tr', () => {
    const { container } = renderTable({ readOnly: true })

    expect(container.querySelectorAll('tr')).toHaveLength(2)
  })
})
